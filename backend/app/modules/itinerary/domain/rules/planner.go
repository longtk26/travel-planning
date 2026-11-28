package rules

import (
	"math"
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/itinerary/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/geo"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
)

// interestMatch maps a traveller interest to the categories and tags it favours.
var interestMatch = map[string]struct {
	categories []string
	tags       []string
}{
	"nature":    {categories: []string{entity.CategoryNature, entity.CategoryViewpoint}, tags: []string{"nature", "view", "beach", "sunrise", "sunset"}},
	"food":      {categories: []string{entity.CategoryFood, entity.CategoryMarket}, tags: []string{"local-food", "street-food"}},
	"cafe":      {categories: []string{entity.CategoryCafe}, tags: []string{"coffee"}},
	"photo":     {categories: []string{entity.CategoryViewpoint}, tags: []string{"check-in", "view", "sunrise", "sunset"}},
	"nightlife": {categories: []string{entity.CategoryNightlife}, tags: []string{"night"}},
	"culture":   {categories: []string{entity.CategoryAttraction}, tags: []string{"culture", "history"}},
	"adventure": {categories: []string{entity.CategoryNature}, tags: []string{"adventure", "hiking"}},
	"family":    {categories: nil, tags: []string{"family"}},
}

// InterestFit is a multiplier ≥ 1 rewarding places that match the traveller's interests (E1-S8 idea).
func InterestFit(p *entity.PlaceFacts, interests []string) float64 {
	fit := 1.0
	for _, interest := range interests {
		m, ok := interestMatch[interest]
		if !ok {
			continue
		}
		if slices.Contains(m.categories, p.Category) || slices.ContainsFunc(m.tags, p.HasTag) {
			fit += 0.2
		}
	}
	return math.Min(fit, 1.6)
}

type PlanRequest struct {
	Frames    []DayFrame
	Places    []*entity.PlaceFacts // visible catalog places
	Interests []string
	Pace      entity.Pace
	MustVisit []string
	Exclude   map[string]bool // places the plan must not use (already elsewhere in the trip)
	Fixed     [][]entity.Item // locked items per day (they take room in the day)
	Note      func(p *entity.PlaceFacts) entity.LocalizedText
}

type rankedPlace struct {
	p      *entity.PlaceFacts
	weight float64
	must   bool
}

// HeuristicProposal builds a proposal without an LLM: pick the best places for the traveller's interests with
// category variety, split them into days by proximity and order each day by time of day and distance.
// It is the default planner when no LLM is configured and the last fallback when everything else fails.
func HeuristicProposal(req PlanRequest) (Proposal, []string) {
	days := len(req.Frames)
	prop := Proposal{Days: make([]ProposedDay, days)}
	if days == 0 {
		return prop, nil
	}
	wantsNightlife := slices.Contains(req.Interests, "nightlife")
	cafesPerDay := 1
	if slices.Contains(req.Interests, "cafe") {
		cafesPerDay = 2
	}

	var ranked []rankedPlace
	var mealPool []rankedPlace
	for _, p := range req.Places {
		if p.Hidden || req.Exclude[p.ID] {
			continue
		}
		must := slices.Contains(req.MustVisit, p.ID)
		w := p.Score * InterestFit(p, req.Interests)
		if p.Category == entity.CategoryFood {
			if p.Eligible || must {
				mealPool = append(mealPool, rankedPlace{p: p, weight: w, must: must})
			}
			if !must {
				continue
			}
		}
		if !must && (!p.Eligible || p.Location == nil) {
			continue
		}
		if !must && p.Category == entity.CategoryNightlife && !wantsNightlife {
			continue
		}
		if must {
			w += 100
		}
		ranked = append(ranked, rankedPlace{p: p, weight: w, must: must})
	}
	byWeight := func(a, b rankedPlace) int {
		if a.weight != b.weight {
			if a.weight > b.weight {
				return -1
			}
			return 1
		}
		return compareStrings(a.p.ID, b.p.ID)
	}
	slices.SortFunc(ranked, byWeight)
	slices.SortFunc(mealPool, byWeight)

	capacity := DayCapacities(req.Frames, req.Pace, req.Fixed)
	total := 0
	for _, c := range capacity {
		total += c
	}

	// Category caps keep variety: no trip made only of cafés or only of temples.
	caps := map[string]int{
		entity.CategoryAttraction: max(2, int(math.Ceil(float64(total)*0.5))),
		entity.CategoryNature:     max(1, int(math.Ceil(float64(total)*0.4))),
		entity.CategoryViewpoint:  max(1, int(math.Ceil(float64(total)*0.3))),
		entity.CategoryMarket:     max(1, int(math.Ceil(float64(total)*0.2))),
		entity.CategoryCafe:       cafesPerDay * days,
		entity.CategoryNightlife:  days,
		entity.CategoryFood:       days,
	}
	count := map[string]int{}
	var picked []rankedPlace
	var pickedKeys []string
	for _, r := range ranked {
		if len(picked) >= total && !r.must {
			break
		}
		if !r.must && count[r.p.Category] >= caps[r.p.Category] {
			continue
		}
		key := textnorm.SearchKey(r.p.Name)
		if !r.must && isNearDuplicate(key, pickedKeys) {
			continue
		}
		pickedKeys = append(pickedKeys, key)
		count[r.p.Category]++
		picked = append(picked, r)
	}

	assigned, centers := clusterIntoDays(picked, capacity, req.Frames)
	balanceEvenings(assigned, req.Frames, req.Pace)
	for d := range days {
		prop.Days[d] = ProposedDay{Stops: orderDay(assigned[d], req.Note)}
	}
	addBackups(&prop, ranked, picked, centers, req, caps)

	pool := make([]string, 0, len(mealPool))
	for _, r := range mealPool {
		pool = append(pool, r.p.ID)
	}
	return prop, pool
}

// DayCapacities is how many activities fit each day: the pace's count scaled by the free hours left after meals
// and locked items.
func DayCapacities(frames []DayFrame, p entity.Pace, fixed [][]entity.Item) []int {
	pace := PaceProfileFor(p)
	fullDay := float64(pace.DayEnd - pace.DayStart - 3*60)
	capacity := make([]int, len(frames))
	for i, f := range frames {
		free := float64(f.ActivityEnd()-f.Start) - mealMinutes(f)
		if i < len(fixed) {
			for _, it := range fixed[i] {
				if it.Type != entity.ItemMeal {
					free -= float64(it.DurationMin())
				}
			}
		}
		capacity[i] = max(0, int(math.Round(float64(pace.ActivitiesPerDay)*free/fullDay)))
	}
	return capacity
}

// isNearDuplicate catches Google listing one place twice (e.g. "Đảo Ký Ức Hội An" and
// "Đảo Ký Ức Hội An - Cổng đón khách"): one name key is a prefix of the other.
func isNearDuplicate(key string, keys []string) bool {
	if len(key) < 6 {
		return false
	}
	for _, k := range keys {
		if len(k) >= 6 && (strings.HasPrefix(key, k) || strings.HasPrefix(k, key)) {
			return true
		}
	}
	return false
}

func mealMinutes(f DayFrame) float64 {
	total := 0
	for _, m := range DefaultMealWindows {
		if MealRequired(m, f) {
			total += m.Duration
		}
	}
	return float64(total)
}

// eveningSlots is how many evening-only stops fit after dinner.
func eveningSlots(f DayFrame, pace entity.Pace) int {
	end := f.ActivityEnd()
	switch {
	case end < 20*60+30:
		return 0
	case pace == entity.PacePacked && end >= 21*60+30:
		return 2
	}
	return 1
}

func isEvening(p *entity.PlaceFacts) bool { return bestTimeStart(p) >= 17*60 }

// balanceEvenings keeps each day's evening-only stops within its after-dinner slots: extras move to a day with a free
// evening where they are open, otherwise they are left out (must-visit places always stay).
func balanceEvenings(days [][]rankedPlace, frames []DayFrame, pace entity.Pace) {
	count := func(d int) int {
		n := 0
		for _, r := range days[d] {
			if isEvening(r.p) {
				n++
			}
		}
		return n
	}
	for d := range days {
		for count(d) > eveningSlots(frames[d], pace) {
			// The weakest evening stop of the day (lists are in weight order) moves or goes.
			idx := -1
			for i := len(days[d]) - 1; i >= 0; i-- {
				if isEvening(days[d][i].p) && !days[d][i].must {
					idx = i
					break
				}
			}
			if idx < 0 {
				break
			}
			r := days[d][idx]
			days[d] = slices.Delete(days[d], idx, idx+1)
			for o := range days {
				if o != d && count(o) < eveningSlots(frames[o], pace) &&
					OpenDuring(r.p.Hours, frames[o].Date, 17*60, frames[o].ActivityEnd()) {
					days[o] = append(days[o], r)
					break
				}
			}
		}
	}
}

// backupsPerDay are extra nearby stops the scheduler may use to fill a gap (e.g. when planned stops are evening-only).
const backupsPerDay = 3

// addBackups appends, per day, the best unpicked places near the day's centre that are open that day.
func addBackups(prop *Proposal, ranked, picked []rankedPlace, centers []entity.GeoPoint, req PlanRequest, caps map[string]int) {
	taken := map[string]bool{}
	var keys []string
	for _, r := range picked {
		taken[r.p.ID] = true
		keys = append(keys, textnorm.SearchKey(r.p.Name))
	}
	for d, f := range req.Frames {
		type cand struct {
			p     *entity.PlaceFacts
			score float64
		}
		var cs []cand
		for _, r := range ranked {
			p := r.p
			if taken[p.ID] || p.Category == entity.CategoryNightlife || caps[p.Category] == 0 || p.Location == nil ||
				!OpenDuring(p.Hours, f.Date, f.Start, f.ActivityEnd()) || isNearDuplicate(textnorm.SearchKey(p.Name), keys) {
				continue
			}
			score := r.weight
			if d < len(centers) {
				score -= 0.3 * geo.HaversineMeters(p.Location.Lat, p.Location.Lng, centers[d].Lat, centers[d].Lng) / 1000
			}
			cs = append(cs, cand{p, score})
		}
		slices.SortStableFunc(cs, func(a, b cand) int {
			switch {
			case a.score > b.score:
				return -1
			case a.score < b.score:
				return 1
			}
			return 0
		})
		for _, c := range cs[:min(backupsPerDay, len(cs))] {
			taken[c.p.ID] = true
			keys = append(keys, textnorm.SearchKey(c.p.Name))
			stop := ProposedStop{PlaceID: c.p.ID, Backup: true}
			if req.Note != nil {
				stop.Note = req.Note(c.p)
			}
			prop.Days[d].Stops = append(prop.Days[d].Stops, stop)
		}
	}
}

// clusterIntoDays splits places into days by proximity (capacity-bounded k-means seeded with the best places).
// A place is not put on a day it is closed. Returns the days and their centres.
func clusterIntoDays(picked []rankedPlace, capacity []int, frames []DayFrame) ([][]rankedPlace, []entity.GeoPoint) {
	days := len(capacity)
	out := make([][]rankedPlace, days)
	if len(picked) == 0 {
		return out, nil
	}
	// Seeds: the best place, then repeatedly the best-weighted place far from existing seeds.
	var centers []entity.GeoPoint
	for _, r := range picked {
		if r.p.Location == nil {
			continue
		}
		if len(centers) == 0 {
			centers = append(centers, *r.p.Location)
			continue
		}
		if len(centers) >= days {
			break
		}
		if minDistance(*r.p.Location, centers) > 2500 {
			centers = append(centers, *r.p.Location)
		}
	}
	for len(centers) < days && len(centers) > 0 {
		centers = append(centers, centers[len(centers)-1])
	}

	assign := func() [][]rankedPlace {
		res := make([][]rankedPlace, days)
		left := slices.Clone(capacity)
		for _, r := range picked { // weight order: strong places get their nearest day first
			best := -1
			bestD := math.Inf(1)
			for d := range days {
				if left[d] <= 0 && !r.must {
					continue
				}
				if f := frames[d]; !OpenDuring(r.p.Hours, f.Date, f.Start, f.ActivityEnd()) {
					continue
				}
				dist := 0.0
				if r.p.Location != nil && len(centers) > 0 {
					dist = geo.HaversineMeters(r.p.Location.Lat, r.p.Location.Lng, centers[d].Lat, centers[d].Lng)
				}
				if dist < bestD {
					best, bestD = d, dist
				}
			}
			if best < 0 {
				continue
			}
			res[best] = append(res[best], r)
			left[best]--
		}
		return res
	}

	out = assign()
	for range 4 {
		for d := range days {
			if c, ok := centroid(out[d]); ok {
				centers[d] = c
			}
		}
		out = assign()
	}
	return out, centers
}

func minDistance(p entity.GeoPoint, points []entity.GeoPoint) float64 {
	best := math.Inf(1)
	for _, q := range points {
		best = math.Min(best, geo.HaversineMeters(p.Lat, p.Lng, q.Lat, q.Lng))
	}
	return best
}

func centroid(rs []rankedPlace) (entity.GeoPoint, bool) {
	var lat, lng float64
	n := 0
	for _, r := range rs {
		if r.p.Location != nil {
			lat += r.p.Location.Lat
			lng += r.p.Location.Lng
			n++
		}
	}
	if n == 0 {
		return entity.GeoPoint{}, false
	}
	return entity.GeoPoint{Lat: lat / float64(n), Lng: lng / float64(n)}, true
}

// timeBucket orders a day: morning spots, then anytime, afternoon, evening and night.
func timeBucket(p *entity.PlaceFacts) int {
	switch p.BestTimeOfDay {
	case "morning":
		return 0
	case "afternoon":
		return 2
	case "evening":
		return 3
	case "night":
		return 4
	case "any":
		return 1
	}
	switch p.Category {
	case entity.CategoryNature, entity.CategoryViewpoint:
		return 0
	case entity.CategoryCafe:
		return 2
	case entity.CategoryMarket:
		return 3
	case entity.CategoryNightlife:
		return 4
	}
	return 1
}

// orderDay sorts by time bucket, then walks nearest-neighbour inside each bucket.
func orderDay(rs []rankedPlace, note func(p *entity.PlaceFacts) entity.LocalizedText) []ProposedStop {
	buckets := map[int][]rankedPlace{}
	for _, r := range rs {
		b := timeBucket(r.p)
		buckets[b] = append(buckets[b], r)
	}
	var stops []ProposedStop
	var last *entity.GeoPoint
	for b := 0; b <= 4; b++ {
		group := buckets[b]
		for len(group) > 0 {
			idx := 0
			if last != nil {
				bestD := math.Inf(1)
				for i, r := range group {
					if r.p.Location == nil {
						continue
					}
					if d := geo.HaversineMeters(last.Lat, last.Lng, r.p.Location.Lat, r.p.Location.Lng); d < bestD {
						idx, bestD = i, d
					}
				}
			}
			r := group[idx]
			group = slices.Delete(group, idx, idx+1)
			stop := ProposedStop{PlaceID: r.p.ID}
			if note != nil {
				stop.Note = note(r.p)
			}
			stops = append(stops, stop)
			if r.p.Location != nil {
				last = r.p.Location
			}
		}
	}
	return stops
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
