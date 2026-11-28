package rules

import (
	"slices"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
)

// A proposal says which places to visit on which day and in what order (from the LLM, a template or the
// heuristic planner). The scheduler turns it into timed blocks that respect the hard constraints.

type ProposedStop struct {
	PlaceID   string
	Note      entity.LocalizedText
	NotBefore int  // minute of day; 0 = no constraint
	Backup    bool // filler used only when no planned stop fits; never reported as dropped
}

type ProposedDay struct {
	Stops []ProposedStop
	Meals map[string]*ProposedStop // meal kind → preferred place; missing = pick from the meal pool
}

type Proposal struct {
	Days []ProposedDay
}

type DropReason string

const (
	DropClosed  DropReason = "closed"  // not open at all during the day's window
	DropNoTime  DropReason = "no_time" // open, but the day was full or the slot did not fit
	DropUnknown DropReason = "unknown" // not a visible catalog place
)

type Dropped struct {
	DayIndex int
	PlaceID  string
	Reason   DropReason
}

type ScheduleInput struct {
	Frame       DayFrame
	Day         ProposedDay
	Fixed       []entity.Item // locked items: kept at their times
	MealPool    []string      // food place ids, best first, used when a meal has no preferred place
	Places      map[string]*entity.PlaceFacts
	Used        map[string]bool // places already in the trip; shared across days and updated
	Constraints Constraints
	Travel      TravelFunc
	NewID       func() string
	MealNote    func(p *entity.PlaceFacts, kind string) entity.LocalizedText // optional
	// MaxActivities stops backups once the day has this many activities (0 = no backups used).
	MaxActivities int
	// StayLocation places check-in/out items at the chosen stay (Epic 4); nil = no stay chosen.
	StayLocation *entity.GeoPoint
}

const (
	maxOpeningWait     = 45 // wait at most this long for a place to open
	unknownTransferMin = 15 // move to or from a spot whose location is unknown (bus station, the stay)
	mealPoolLookahead  = 15
	mealTravelMin      = 40 // activities before a meal end early enough to reach a restaurant
)

type scheduler struct {
	in       ScheduleInput
	items    []entity.Item
	t        int
	prevLoc  *entity.GeoPoint
	hasPrev  bool
	fixed    []entity.Item
	fi       int
	mealDone map[string]bool
	pending  []ProposedStop
	dropped  []Dropped
	checkIn  bool // still to do
	checkOut bool
	relaxed  bool // second pass: best time of day is ignored so a stop is not dropped just for it
	placed   int  // activities placed so far
	wait     int  // longest wait for a place to open; raised when the afternoon would otherwise be empty
}

// bestTimeStart keeps evening and night places for the evening (soft: dropped in the relaxed pass).
func bestTimeStart(p *entity.PlaceFacts) int {
	switch p.BestTimeOfDay {
	case "evening":
		return 17 * 60
	case "night":
		return 19 * 60
	case "":
		// No curated time: bars and night-tagged spots (night markets) still belong to the evening.
		if p.Category == entity.CategoryNightlife {
			return 19 * 60
		}
		if p.HasTag("night") {
			return 18 * 60
		}
	}
	return 0
}

// ScheduleDay times one day of a proposal. Stops that cannot fit are returned as dropped.
func ScheduleDay(in ScheduleInput) ([]entity.Item, []Dropped) {
	f := in.Frame
	s := &scheduler{in: in, t: f.Start, mealDone: map[string]bool{}, checkIn: f.CheckIn, checkOut: f.CheckOut, wait: maxOpeningWait}

	for _, it := range in.Fixed {
		if it.Type == entity.ItemTransport && (it.Kind == entity.KindArrive || it.Kind == entity.KindDepart) {
			continue // regenerated from the frame
		}
		s.fixed = append(s.fixed, it)
		switch {
		case it.Type == entity.ItemMeal:
			s.mealDone[it.Kind] = true
		case it.Type == entity.ItemAccommodation && it.Kind == entity.KindCheckIn:
			s.checkIn = false
		case it.Type == entity.ItemAccommodation && it.Kind == entity.KindCheckOut:
			s.checkOut = false
		}
		if it.PlaceID != nil {
			in.Used[*it.PlaceID] = true
		}
	}
	slices.SortStableFunc(s.fixed, func(a, b entity.Item) int { return a.StartMin - b.StartMin })

	for _, stop := range in.Day.Stops {
		p := in.Places[stop.PlaceID]
		switch {
		case p == nil || p.Hidden:
			s.dropped = append(s.dropped, Dropped{DayIndex: f.Index, PlaceID: stop.PlaceID, Reason: DropUnknown})
		case in.Used[stop.PlaceID] || slices.ContainsFunc(s.pending, func(x ProposedStop) bool { return x.PlaceID == stop.PlaceID }):
			// already in the trip: skip silently
		default:
			s.pending = append(s.pending, stop)
		}
	}

	if f.Arrive {
		s.emit(entity.Item{Type: entity.ItemTransport, Kind: entity.KindArrive, StartMin: f.Start, EndMin: min(f.Start+f.ArriveBlock, MinutesPerDay)})
	}
	s.run()
	s.finish()
	return s.items, s.dropped
}

func (s *scheduler) run() {
	f, c := s.in.Frame, s.in.Constraints
	for guard := 0; guard < 200; guard++ {
		if s.fi < len(s.fixed) && s.fixed[s.fi].StartMin <= s.t {
			s.emitFixed()
			continue
		}
		limit := f.ActivityEnd()
		if s.fi < len(s.fixed) {
			limit = min(limit, s.fixed[s.fi].StartMin)
		}

		// Check out right after breakfast on the last day.
		if s.checkOut && !s.mealPending(entity.KindBreakfast) {
			s.checkOut = false
			start := s.stayStart()
			if end := start + CheckOutBlockMin; end <= min(c.CheckOutMin, limit) {
				s.emitAtStay(entity.KindCheckOut, start, end)
			}
			continue
		}
		// Check in at the first free moment after the check-in time.
		if start := s.stayStart(); s.checkIn && s.t >= c.CheckInMin && start+CheckInBlockMin <= limit {
			s.checkIn = false
			s.emitAtStay(entity.KindCheckIn, start, start+CheckInBlockMin)
			continue
		}

		if m, ok := s.nextMeal(); ok {
			latestStart := min(m.End, limit) - m.Duration
			if s.t > latestStart {
				s.mealDone[m.Kind] = true // missed: the validator reports it
				continue
			}
			// Meals happen around the middle of their window; before that, fit activities that end in time.
			dueAt := m.Start + (m.End-m.Start-m.Duration)/2
			if s.t < dueAt && s.placeActivity(min(limit, latestStart-mealTravelMin)) {
				continue
			}
			// Nothing fits before the meal: check in first if the stay is open by then, rather than wait hours for an
			// evening stop and check in late.
			if s.checkIn && s.t < c.CheckInMin && c.CheckInMin+CheckInBlockMin <= min(limit, m.Start) {
				s.t = c.CheckInMin
				continue
			}
			// The afternoon would sit empty for 2 hours or more: wait for a place that opens later, or let an evening
			// stop come early, rather than drop them.
			if !s.relaxed && m.Start-s.t >= 120 {
				s.relaxed, s.wait = true, m.Start-s.t
				placed := s.placeActivity(min(limit, latestStart-mealTravelMin))
				s.relaxed, s.wait = false, maxOpeningWait
				if placed {
					continue
				}
			}
			if !s.placeMeal(m, limit) {
				s.mealDone[m.Kind] = true
			}
			continue
		}
		if s.placeActivity(limit) {
			continue
		}
		if s.fi < len(s.fixed) {
			s.emitFixed()
			continue
		}
		if s.checkIn && s.t < c.CheckInMin && c.CheckInMin+CheckInBlockMin <= f.ActivityEnd() {
			s.t = c.CheckInMin // nothing else fits: go to the stay
			continue
		}
		// Last pass for planned stops left over: ignore best time of day and wait as long as needed for opening.
		if !s.relaxed && slices.ContainsFunc(s.pending, func(p ProposedStop) bool { return !p.Backup }) {
			s.relaxed, s.wait = true, MinutesPerDay
			continue
		}
		break
	}
}

func (s *scheduler) finish() {
	f, c := s.in.Frame, s.in.Constraints
	for s.fi < len(s.fixed) {
		s.emitFixed()
	}
	if s.checkIn {
		if start := max(s.stayStart(), c.CheckInMin); start+CheckInBlockMin <= f.ActivityEnd() {
			s.emitAtStay(entity.KindCheckIn, start, start+CheckInBlockMin)
		}
	}
	if f.Depart {
		start := max(s.t, f.End-f.DepartBlock)
		end := min(start+f.DepartBlock, MinutesPerDay)
		if end > start {
			s.emit(entity.Item{Type: entity.ItemTransport, Kind: entity.KindDepart, StartMin: start, EndMin: end})
		}
	}
	for _, stop := range s.pending {
		if stop.Backup {
			continue
		}
		p := s.in.Places[stop.PlaceID]
		reason := DropNoTime
		if !OpenDuring(p.Hours, f.Date, f.Start, f.ActivityEnd()) {
			reason = DropClosed
		}
		s.dropped = append(s.dropped, Dropped{DayIndex: f.Index, PlaceID: stop.PlaceID, Reason: reason})
	}
}

func (s *scheduler) mealPending(kind string) bool {
	m, ok := s.in.Constraints.Meal(kind)
	return ok && !s.mealDone[kind] && MealRequired(m, s.in.Frame)
}

func (s *scheduler) nextMeal() (MealWindow, bool) {
	for _, m := range s.in.Constraints.Meals {
		if !s.mealDone[m.Kind] && MealRequired(m, s.in.Frame) {
			return m, true
		}
	}
	return MealWindow{}, false
}

// earliestFrom is when the group can be at loc, coming from the previous stop.
func (s *scheduler) earliestFrom(loc *entity.GeoPoint) int {
	if !s.hasPrev {
		return s.t
	}
	if s.prevLoc == nil || loc == nil {
		return s.t + unknownTransferMin
	}
	need, _ := gapNeeded(s.in.Travel, s.prevLoc, loc, s.in.Constraints.BufferMin)
	return s.t + need
}

// stayStart is when the group can be at the stay: after the ride from the previous stop when the stay is chosen,
// right away otherwise (its location is unknown, Epic 2 behaviour).
func (s *scheduler) stayStart() int {
	if s.in.StayLocation == nil {
		return s.t
	}
	return s.earliestFrom(s.in.StayLocation)
}

// fitsBeforeFixed checks there is time to reach the next locked item after ending at loc.
func (s *scheduler) fitsBeforeFixed(loc *entity.GeoPoint, end int) bool {
	if s.fi >= len(s.fixed) {
		return true
	}
	next := &s.fixed[s.fi]
	need, _ := gapNeeded(s.in.Travel, loc, ItemLocation(next, s.in.Places), s.in.Constraints.BufferMin)
	return end+need <= next.StartMin
}

// placeActivity schedules the first pending stop (in proposal order) that fits before limit; backups are tried
// only when no planned stop fits and the day has room left.
func (s *scheduler) placeActivity(limit int) bool {
	if s.tryPlace(limit, false) {
		return true
	}
	planned := 0
	for _, p := range s.pending {
		if !p.Backup {
			planned++
		}
	}
	// Room is reserved for planned stops still to come (e.g. an evening bar).
	return s.placed+planned < s.in.MaxActivities && s.tryPlace(limit, true)
}

func (s *scheduler) tryPlace(limit int, backup bool) bool {
	date := s.in.Frame.Date
	for i, stop := range s.pending {
		if stop.Backup != backup {
			continue
		}
		p := s.in.Places[stop.PlaceID]
		notBefore := stop.NotBefore
		if !s.relaxed {
			notBefore = max(notBefore, bestTimeStart(p))
		}
		start := max(s.earliestFrom(p.Location), notBefore)
		start, ok := EarliestStart(p.Hours, date, start, p.DurationMin, s.wait)
		if !ok {
			continue
		}
		end := start + p.DurationMin
		if end > limit || !s.fitsBeforeFixed(p.Location, end) {
			continue
		}
		id := p.ID
		s.emit(entity.Item{Type: entity.ItemActivity, StartMin: start, EndMin: end, PlaceID: &id, Note: stop.Note})
		s.in.Used[p.ID] = true
		s.pending = slices.Delete(s.pending, i, i+1)
		s.placed++
		return true
	}
	return false
}

// placeMeal picks the preferred place if it fits, otherwise the best nearby open place from the pool, otherwise a
// generic "eat nearby" block.
func (s *scheduler) placeMeal(m MealWindow, limit int) bool {
	date := s.in.Frame.Date
	end := min(m.End, limit)
	try := func(id string) (int, bool) {
		p := s.in.Places[id]
		if p == nil || p.Hidden || s.in.Used[id] {
			return 0, false
		}
		start, ok := EarliestStart(p.Hours, date, max(s.earliestFrom(p.Location), m.Start), m.Duration, 30)
		if !ok || start+m.Duration > end || !s.fitsBeforeFixed(p.Location, start+m.Duration) {
			return 0, false
		}
		return start, true
	}

	var note entity.LocalizedText
	chosen, chosenStart := "", 0
	if pref := s.in.Day.Meals[m.Kind]; pref != nil {
		if start, ok := try(pref.PlaceID); ok {
			chosen, chosenStart, note = pref.PlaceID, start, pref.Note
		}
	}
	if chosen == "" {
		bestUtil := 0.0
		looked := 0
		for _, id := range s.in.MealPool {
			if looked >= mealPoolLookahead {
				break
			}
			if s.in.Used[id] {
				continue
			}
			looked++
			start, ok := try(id)
			if !ok {
				continue
			}
			p := s.in.Places[id]
			util := p.Score - 0.01*float64(start-m.Start)
			if s.prevLoc != nil && p.Location != nil {
				util -= 0.25 * geo.HaversineMeters(s.prevLoc.Lat, s.prevLoc.Lng, p.Location.Lat, p.Location.Lng) / 1000
			}
			if chosen == "" || util > bestUtil {
				chosen, chosenStart, bestUtil = id, start, util
			}
		}
		if chosen != "" && s.in.MealNote != nil {
			note = s.in.MealNote(s.in.Places[chosen], m.Kind)
		}
	}

	if chosen == "" {
		start := max(s.earliestFrom(nil), m.Start)
		if start+m.Duration > end || !s.fitsBeforeFixed(nil, start+m.Duration) {
			return false
		}
		// No place: eat near the previous stop; the location stays the previous stop's.
		loc := s.prevLoc
		s.emit(entity.Item{Type: entity.ItemMeal, Kind: m.Kind, StartMin: start, EndMin: start + m.Duration})
		s.prevLoc = loc
		s.mealDone[m.Kind] = true
		return true
	}
	id := chosen
	s.emit(entity.Item{Type: entity.ItemMeal, Kind: m.Kind, StartMin: chosenStart, EndMin: chosenStart + m.Duration, PlaceID: &id, Note: note})
	s.in.Used[id] = true
	s.mealDone[m.Kind] = true
	return true
}

func (s *scheduler) emitAtStay(kind string, start, end int) {
	s.emit(entity.Item{Type: entity.ItemAccommodation, Kind: kind, StartMin: start, EndMin: end, Location: s.in.StayLocation})
}

func (s *scheduler) emitFixed() {
	it := s.fixed[s.fi]
	s.fi++
	s.items = append(s.items, it)
	s.t = max(s.t, it.EndMin)
	s.prevLoc = ItemLocation(&it, s.in.Places)
	s.hasPrev = true
}

func (s *scheduler) emit(it entity.Item) {
	it.ID = s.in.NewID()
	s.items = append(s.items, it)
	s.t = it.EndMin
	s.prevLoc = ItemLocation(&it, s.in.Places)
	s.hasPrev = true
}
