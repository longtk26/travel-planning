package usecases

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/rules"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
)

// GetGuide is the public transport page of a destination (E3-S1…S5 without trip context).
func (uc *TransportUseCases) GetGuide(ctx context.Context, destinationSlug, origin, lang string) (transportin.DestinationGuide, error) {
	d, err := uc.destinationBySlug(ctx, destinationSlug)
	if err != nil {
		return transportin.DestinationGuide{}, err
	}
	if d.Abroad { // only Vietnamese prices, apps and operators are known
		return transportin.DestinationGuide{}, exceptions.ErrNotFound("There is no transport information outside Vietnam", nil)
	}
	lang = normLang(lang)
	g, err := uc.Guide(ctx, d.ID, origin, lang)
	if err != nil {
		return transportin.DestinationGuide{}, exceptions.ErrInternalServerError("Failed to load transport guide", err)
	}
	name := d.NameVi
	if lang == "en" && d.NameEn != "" {
		name = d.NameEn
	}
	return transportin.DestinationGuide{
		Destination: transportin.DestinationRef{ID: d.ID, Slug: d.Slug, SlugEn: d.SlugEn, Name: name},
		Guide:       g,
	}, nil
}

// destinationData is everything curated about a destination's transport.
type destinationData struct {
	profile    entity.Profile
	hasProfile bool
	routes     []entity.IntercityRoute // every origin
	points     []entity.ArrivalPoint
	options    []entity.LocalOption
	curated    map[string]entity.Provider // by slug: route operators and the profile's apps/taxis
	local      []entity.Provider          // bound to the destination (rentals), snapshot loaded
}

func (uc *TransportUseCases) loadDestination(ctx context.Context, destinationID string, withLocalProviders bool) (*destinationData, error) {
	data := &destinationData{profile: entity.Profile{DestinationID: destinationID}, curated: map[string]entity.Provider{}}
	p, err := uc.catalog.FindProfile(ctx, destinationID)
	switch {
	case err == nil:
		data.profile, data.hasProfile = *p, true
	case !errors.Is(err, domain.ErrNotFound):
		return nil, err
	}
	if data.routes, err = uc.catalog.ListRoutes(ctx, destinationID, ""); err != nil {
		return nil, err
	}
	if data.points, err = uc.catalog.ListArrivalPoints(ctx, destinationID); err != nil {
		return nil, err
	}
	if data.options, err = uc.catalog.ListLocalOptions(ctx, destinationID); err != nil {
		return nil, err
	}
	slugs := slices.Clone(data.profile.ProviderSlugs)
	for _, r := range data.routes {
		slugs = append(slugs, r.ProviderSlugs...)
	}
	slices.Sort(slugs)
	curated, err := uc.providers.FindCurated(ctx, slices.Compact(slugs))
	if err != nil {
		return nil, err
	}
	for _, c := range curated {
		data.curated[c.Slug] = c
	}
	if withLocalProviders {
		if data.local, err = uc.providers.ListForDestination(ctx, destinationID, uc.now()); err != nil {
			return nil, err
		}
	}
	return data, nil
}

// hasRideApps: ride-hailing exists where the profile lists an app; without a curated profile we assume it does
// (the itinerary's default estimate before Epic 3).
func (d *destinationData) hasRideApps() bool {
	if !d.hasProfile {
		return true
	}
	return slices.ContainsFunc(d.profile.ProviderSlugs, func(s string) bool {
		p, ok := d.curated[s]
		return ok && p.Type == entity.ProviderRideHailing
	})
}

func (d *destinationData) model() rules.LocalModel {
	return rules.NewLocalModel(d.options, d.profile, d.hasRideApps())
}

// Guide implements ITransportCatalog.
func (uc *TransportUseCases) Guide(ctx context.Context, destinationID, origin, lang string) (transportin.Guide, error) {
	lang = normLang(lang)
	data, err := uc.loadDestination(ctx, destinationID, true)
	if err != nil {
		return transportin.Guide{}, err
	}
	now := uc.now()
	g := transportin.Guide{
		Origin:        origin,
		Origins:       []string{},
		Intercity:     []transportin.IntercityOption{},
		ArrivalPoints: make([]transportin.ArrivalPoint, 0, len(data.points)),
		Local:         []transportin.LocalOption{},
		RideApps:      []transportin.Provider{},
		Taxis:         []transportin.Provider{},
		Rentals:       []transportin.Provider{},
		Profile: transportin.Profile{
			Warnings: nonNil(data.profile.Warnings), RainyMonths: nonNil(data.profile.RainyMonths),
			WalkableCenter: data.profile.WalkableCenter, Note: data.profile.Note.In(lang),
		},
	}

	points := map[string]*transportin.ArrivalPoint{}
	for i := range data.points {
		g.ArrivalPoints = append(g.ArrivalPoints, arrivalPointView(&data.points[i], lang))
	}
	for i := range g.ArrivalPoints {
		points[g.ArrivalPoints[i].ID] = &g.ArrivalPoints[i]
	}

	for i := range data.routes {
		r := &data.routes[i]
		if !slices.Contains(g.Origins, r.Origin) {
			g.Origins = append(g.Origins, r.Origin)
		}
		if r.Origin != origin {
			continue
		}
		opt := transportin.IntercityOption{
			ID: r.ID, Slug: r.Slug, Origin: r.Origin, Mode: string(r.Mode), Title: r.Title.In(lang),
			DurationMin: r.DurationMin, DeparturesOut: departures(r.DeparturesOut, r.DurationMin),
			DeparturesBack: departures(r.DeparturesBack, r.DurationMin),
			PriceMinVnd:    r.PriceMinVnd, PriceMaxVnd: r.PriceMaxVnd, Pickup: r.Pickup.In(lang),
			Pros: nonNil(r.Pros), Cons: nonNil(r.Cons), Providers: []transportin.Provider{}, Note: r.Note.In(lang),
			BoardingLeadMin: rules.BoardingLeadMin(r.Mode), VerifiedAt: dateString(r.VerifiedAt),
			NeedsReview: rules.NeedsReview(r.Verification, now),
		}
		if r.ArrivalPointID != nil {
			if p, ok := points[*r.ArrivalPointID]; ok {
				cp := *p
				opt.ArrivalPoint = &cp
			}
		}
		for _, slug := range r.ProviderSlugs {
			if p, ok := data.curated[slug]; ok {
				opt.Providers = append(opt.Providers, uc.providerView(&p, lang))
			}
		}
		g.Intercity = append(g.Intercity, opt)
	}

	model := data.model()
	curatedKeys := map[string]bool{}
	for _, o := range data.options {
		curatedKeys[string(o.Mode)+"/"+string(o.Vehicle)] = true
	}
	for _, o := range model.Options {
		curated := curatedKeys[string(o.Mode)+"/"+string(o.Vehicle)]
		g.Local = append(g.Local, transportin.LocalOption{
			Mode: string(o.Mode), Vehicle: string(o.Vehicle), Seats: o.Vehicle.Seats(), PriceUnit: string(o.PriceUnit),
			PriceMinVnd: o.PriceMinVnd, PriceMaxVnd: o.PriceMaxVnd, MinFareVnd: o.MinFareVnd,
			Requirements: nonNil(o.Requirements), Note: o.Note.In(lang), Curated: curated,
			NeedsReview: rules.NeedsReview(o.Verification, now),
		})
	}
	slices.SortStableFunc(g.Local, func(a, b transportin.LocalOption) int {
		return slices.Index(entity.LocalModes, entity.LocalMode(a.Mode)) - slices.Index(entity.LocalModes, entity.LocalMode(b.Mode))
	})

	for _, slug := range data.profile.ProviderSlugs {
		p, ok := data.curated[slug]
		if !ok {
			continue
		}
		switch p.Type {
		case entity.ProviderRideHailing:
			g.RideApps = append(g.RideApps, uc.providerView(&p, lang))
		case entity.ProviderTaxi:
			g.Taxis = append(g.Taxis, uc.providerView(&p, lang))
		}
	}

	rentals := slices.Clone(data.local)
	slices.SortStableFunc(rentals, func(a, b entity.Provider) int {
		sa, sb := providerScore(&a), providerScore(&b)
		switch {
		case sa > sb:
			return -1
		case sa < sb:
			return 1
		}
		return strings.Compare(a.DisplayName(), b.DisplayName())
	})
	google := false
	for i := range rentals {
		p := &rentals[i]
		switch {
		case p.Type.IsRental():
			g.Rentals = append(g.Rentals, uc.providerView(p, lang))
			google = google || p.Source == entity.SourceGoogle
		case p.Type == entity.ProviderTaxi:
			g.Taxis = append(g.Taxis, uc.providerView(p, lang))
		case p.Type == entity.ProviderRideHailing:
			g.RideApps = append(g.RideApps, uc.providerView(p, lang))
		}
	}
	if google {
		g.Attribution = &transportin.Attribution{Provider: "Google Maps", Required: true}
	}
	return g, nil
}

func providerScore(p *entity.Provider) float64 {
	if p.Snapshot != nil {
		return rules.ProviderScore(p.Verified, p.Snapshot.Rating, p.Snapshot.UserRatingCount)
	}
	return rules.ProviderScore(p.Verified, nil, nil)
}

func departures(mins []int, duration int) []transportin.Departure {
	out := make([]transportin.Departure, 0, len(mins))
	for _, m := range mins {
		arrive, offset := rules.Arrival(m, duration)
		out = append(out, transportin.Departure{Time: rules.FormatHHMM(m), ArriveTime: rules.FormatHHMM(arrive), DayOffset: offset})
	}
	return out
}

func arrivalPointView(p *entity.ArrivalPoint, lang string) transportin.ArrivalPoint {
	v := transportin.ArrivalPoint{
		ID: p.ID, Code: p.Code, Kind: string(p.Kind), Name: p.Name.In(lang),
		Location: transportin.GeoPoint{Lat: p.Location.Lat, Lng: p.Location.Lng}, Transfers: make([]transportin.Transfer, 0, len(p.Transfers)),
	}
	for _, t := range p.Transfers {
		v.Transfers = append(v.Transfers, transportin.Transfer{
			Mode: string(t.Mode), Minutes: t.Minutes, PriceMinVnd: t.PriceMinVnd, PriceMaxVnd: t.PriceMaxVnd,
			PriceUnit: string(t.PriceUnit), Note: t.Note.In(lang),
		})
	}
	return v
}

// providerView merges curated fields with the provider's unexpired Google snapshot.
func (uc *TransportUseCases) providerView(p *entity.Provider, lang string) transportin.Provider {
	v := transportin.Provider{
		ID: p.ID, Slug: p.Slug, Type: string(p.Type), Source: string(p.Source), Name: p.DisplayName(),
		Phone: p.ContactPhone(), Website: p.Website, BookingURL: p.BookingURL, AppURL: p.AppURL,
		IOSStoreURL: p.IOSStoreURL, AndroidStoreURL: p.AndroidStoreURL, DeliversToHotel: p.DeliversToHotel,
		Deposit: p.Deposit.In(lang), PriceMinVnd: p.PriceMinVnd, PriceMaxVnd: p.PriceMaxVnd, PriceUnit: string(p.PriceUnit),
		Note: p.Note.In(lang), Verified: p.Verified, VerifiedAt: dateString(p.VerifiedAt),
		NeedsReview: p.Source == entity.SourceCurated && rules.NeedsReview(p.Verification, uc.now()),
	}
	if s := p.Snapshot; s != nil {
		v.Rating, v.RatingCount, v.MapsURL, v.Address = s.Rating, s.UserRatingCount, s.MapsURI, s.Address
		if v.Website == "" {
			v.Website = s.Website
		}
	}
	v.Dial = rules.DialNumber(v.Phone)
	v.ZaloURL = rules.ZaloURL(p.Zalo, v.Phone)
	return v
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
