package usecases

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/domain/rules"
	"github.com/longtk26/travel-planning/backend/app/modules/transport/dto"
	"github.com/longtk26/travel-planning/backend/pkg/exceptions"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

// SeedTransport validates the whole seed first (nothing is written when any row is wrong), then upserts providers
// and replaces each destination's routes, arrival points and local prices in one transaction.
func (uc *TransportUseCases) SeedTransport(ctx context.Context, seed dto.TransportSeedDto) (dto.TransportSeedResultDto, error) {
	var result dto.TransportSeedResultDto
	dests, err := uc.search.ListPlanningDestinations(ctx)
	if err != nil {
		return result, exceptions.ErrInternalServerError("Failed to list destinations", err)
	}
	destIDs := map[string]string{}
	for _, d := range dests {
		destIDs[d.Slug], destIDs[d.SlugEn] = d.ID, d.ID
	}

	v := &seedValidator{destIDs: destIDs, providerTypes: map[string]entity.ProviderType{}}
	providers := v.providers(seed.Providers)
	catalogs := make([]domain.DestinationCatalog, 0, len(seed.Destinations))
	for _, d := range seed.Destinations {
		if c, ok := v.destination(d); ok {
			catalogs = append(catalogs, c)
		}
	}
	if len(v.errs) > 0 {
		return result, exceptions.ErrBadRequest("invalid transport seed:\n  "+strings.Join(v.errs, "\n  "), nil)
	}

	err = uc.tx.Execute(ctx, func(txCtx context.Context) error {
		for i := range providers {
			if _, err := uc.providers.UpsertCurated(txCtx, &providers[i]); err != nil {
				return fmt.Errorf("provider %s: %w", providers[i].Slug, err)
			}
		}
		for _, c := range catalogs {
			counts, err := uc.catalog.ReplaceDestination(txCtx, c)
			if err != nil {
				return fmt.Errorf("destination %s: %w", c.DestinationID, err)
			}
			result.Routes += counts.Routes
			result.ArrivalPoints += counts.ArrivalPoints
			result.LocalOptions += counts.LocalOptions
			result.Removed += counts.Removed
		}
		return nil
	})
	if err != nil {
		return result, exceptions.ErrInternalServerError("Failed to save transport seed", err)
	}
	result.Providers, result.Destinations = len(providers), len(catalogs)
	return result, nil
}

type seedValidator struct {
	destIDs       map[string]string
	providerTypes map[string]entity.ProviderType
	errs          []string
}

func (v *seedValidator) fail(format string, args ...any) {
	v.errs = append(v.errs, fmt.Sprintf(format, args...))
}

func (v *seedValidator) date(where string, s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.ParseInLocation(time.DateOnly, *s, vntime.Location)
	if err != nil {
		v.fail("%s: verified_at must be YYYY-MM-DD", where)
		return nil
	}
	return &t
}

func text(l dto.LocalizedSeedDto) entity.LocalizedText {
	return entity.LocalizedText{Vi: strings.TrimSpace(l.Vi), En: strings.TrimSpace(l.En)}
}

func (v *seedValidator) providers(in []dto.ProviderSeedDto) []entity.Provider {
	out := make([]entity.Provider, 0, len(in))
	for _, s := range in {
		where := "provider " + s.Slug
		t := entity.ProviderType(s.Type)
		switch {
		case s.Slug == "":
			v.fail("provider without slug")
			continue
		case v.providerTypes[s.Slug] != "":
			v.fail("%s: duplicate slug", where)
			continue
		case !t.IsValid():
			v.fail("%s: unknown type %q", where, s.Type)
		case strings.TrimSpace(s.Name) == "":
			v.fail("%s: name is required", where)
		}
		v.providerTypes[s.Slug] = t
		p := entity.Provider{
			Slug: s.Slug, Source: entity.SourceCurated, Type: t, Name: strings.TrimSpace(s.Name), Phone: s.Phone, Zalo: s.Zalo,
			Website: s.Website, BookingURL: s.BookingURL, AppURL: s.AppURL, IOSStoreURL: s.IOSStoreURL,
			AndroidStoreURL: s.AndroidStoreURL, DeliversToHotel: s.DeliversToHotel, Deposit: text(s.Deposit),
			PriceMinVnd: s.PriceMinVnd, PriceMaxVnd: s.PriceMaxVnd, PriceUnit: entity.PriceUnit(s.PriceUnit),
			Note: text(s.Note), Verified: s.Verified, Verification: entity.Verification{VerifiedAt: v.date(where, s.VerifiedAt)},
		}
		if s.Destination != nil && *s.Destination != "" {
			id, ok := v.destIDs[*s.Destination]
			if !ok {
				v.fail("%s: unknown destination %q", where, *s.Destination)
			}
			p.DestinationID = &id
		}
		for _, u := range []string{s.Website, s.BookingURL, s.IOSStoreURL, s.AndroidStoreURL} {
			if u != "" && !strings.HasPrefix(u, "https://") {
				v.fail("%s: URLs must be https (%s)", where, u)
			}
		}
		out = append(out, p)
	}
	return out
}

func (v *seedValidator) destination(s dto.DestinationTransportSeedDto) (domain.DestinationCatalog, bool) {
	id, ok := v.destIDs[s.Destination]
	if !ok {
		v.fail("unknown or unpublished destination %q", s.Destination)
		return domain.DestinationCatalog{}, false
	}
	where := s.Destination
	c := domain.DestinationCatalog{DestinationID: id}

	c.Profile = entity.Profile{
		DestinationID: id, Warnings: s.Profile.Warnings, RainyMonths: s.Profile.RainyMonths,
		WalkableCenter: s.Profile.WalkableCenter, ProviderSlugs: s.Profile.ProviderSlugs, Note: text(s.Profile.Note),
	}
	for _, w := range s.Profile.Warnings {
		if !slices.Contains(entity.DestinationWarnings, w) {
			v.fail("%s: unknown warning %q", where, w)
		}
	}
	for _, m := range s.Profile.RainyMonths {
		if m < 1 || m > 12 {
			v.fail("%s: rainy month %d", where, m)
		}
	}
	for _, slug := range s.Profile.ProviderSlugs {
		if t := v.providerTypes[slug]; t != entity.ProviderRideHailing && t != entity.ProviderTaxi {
			v.fail("%s: profile provider %q must be a curated ride_hailing or taxi provider", where, slug)
		}
	}

	seen := map[string]bool{}
	for _, o := range s.LocalOptions {
		lo := entity.LocalOption{
			Mode: entity.LocalMode(o.Mode), Vehicle: entity.Vehicle(o.Vehicle), PriceUnit: entity.PriceUnit(o.PriceUnit),
			PriceMinVnd: o.PriceMinVnd, PriceMaxVnd: o.PriceMaxVnd, MinFareVnd: o.MinFareVnd, Requirements: o.Requirements,
			Note: text(o.Note), Verification: entity.Verification{VerifiedAt: v.date(where, o.VerifiedAt)},
		}
		key := o.Mode + "/" + o.Vehicle
		wantUnit := entity.PerDay
		if lo.Mode.PerLeg() {
			wantUnit = entity.PerKm
		}
		switch {
		case !lo.Mode.IsValid() || !lo.Vehicle.IsValid():
			v.fail("%s: local option %s is invalid", where, key)
		case seen[key]:
			v.fail("%s: local option %s listed twice", where, key)
		case lo.PriceUnit != wantUnit:
			v.fail("%s: local option %s must be priced %s", where, key, wantUnit)
		case lo.PriceMinVnd <= 0 || lo.PriceMaxVnd < lo.PriceMinVnd:
			v.fail("%s: local option %s has an invalid price range", where, key)
		}
		for _, r := range o.Requirements {
			if !slices.Contains(entity.LocalRequirements, r) {
				v.fail("%s: unknown requirement %q", where, r)
			}
		}
		seen[key] = true
		c.LocalOptions = append(c.LocalOptions, lo)
	}

	codes := map[string]bool{}
	for _, p := range s.ArrivalPoints {
		pw := where + "/" + p.Code
		ap := entity.ArrivalPoint{
			Code: p.Code, Kind: entity.ArrivalKind(p.Kind), Name: text(p.Name), Location: entity.GeoPoint{Lat: p.Lat, Lng: p.Lng},
		}
		switch {
		case p.Code == "" || codes[p.Code]:
			v.fail("%s: arrival point code missing or duplicated", pw)
		case !ap.Kind.IsValid():
			v.fail("%s: unknown kind %q", pw, p.Kind)
		case ap.Name.Vi == "":
			v.fail("%s: name.vi is required", pw)
		case p.Lat < 8 || p.Lat > 24 || p.Lng < 102 || p.Lng > 110:
			v.fail("%s: location is outside Vietnam", pw)
		}
		codes[p.Code] = true
		for _, t := range p.Transfers {
			tr := entity.Transfer{Mode: entity.TransferMode(t.Mode), Minutes: t.Minutes, PriceMinVnd: t.PriceMinVnd,
				PriceMaxVnd: t.PriceMaxVnd, PriceUnit: entity.PriceUnit(t.PriceUnit), Note: text(t.Note)}
			if !tr.Mode.IsValid() || (tr.PriceUnit != entity.PerPerson && tr.PriceUnit != entity.PerVehicle) ||
				tr.Minutes <= 0 || tr.Minutes > 300 || tr.PriceMinVnd < 0 || tr.PriceMaxVnd < tr.PriceMinVnd {
				v.fail("%s: invalid transfer %+v", pw, t)
			}
			ap.Transfers = append(ap.Transfers, tr)
		}
		c.ArrivalPoints = append(c.ArrivalPoints, ap)
	}

	for _, r := range s.Routes {
		rw := "route " + r.Slug
		route := entity.IntercityRoute{
			Slug: r.Slug, Origin: r.Origin, DestinationID: id, Mode: entity.IntercityMode(r.Mode), Title: text(r.Title),
			DurationMin: r.DurationMin, PriceMinVnd: r.PriceMinVnd, PriceMaxVnd: r.PriceMaxVnd, Pickup: text(r.Pickup),
			Pros: r.Pros, Cons: r.Cons, ProviderSlugs: r.Providers, Note: text(r.Note),
			Verification: entity.Verification{VerifiedAt: v.date(rw, r.VerifiedAt)},
		}
		switch {
		case r.Slug == "":
			v.fail("%s: route without slug", where)
		case !entity.IsRouteOrigin(r.Origin):
			v.fail("%s: unknown origin %q", rw, r.Origin)
		case !slices.Contains(entity.IntercityModes, route.Mode):
			v.fail("%s: unknown mode %q", rw, r.Mode)
		case r.DurationMin <= 0 || r.DurationMin > 2*rules.MinutesPerDay:
			v.fail("%s: duration_min out of range", rw)
		case r.PriceMinVnd <= 0 || r.PriceMaxVnd < r.PriceMinVnd:
			v.fail("%s: invalid price range", rw)
		case !codes[r.ArrivalPoint]:
			v.fail("%s: unknown arrival point %q", rw, r.ArrivalPoint)
		}
		route.DeparturesOut = v.times(rw, r.DeparturesOut)
		route.DeparturesBack = v.times(rw, r.DeparturesBack)
		for _, p := range r.Pros {
			if !slices.Contains(entity.RoutePros, p) {
				v.fail("%s: unknown pro %q", rw, p)
			}
		}
		for _, p := range r.Cons {
			if !slices.Contains(entity.RouteCons, p) {
				v.fail("%s: unknown con %q", rw, p)
			}
		}
		for _, p := range r.Providers {
			if v.providerTypes[p] == "" {
				v.fail("%s: unknown provider %q", rw, p)
			}
		}
		c.Routes = append(c.Routes, domain.RouteSeed{Route: route, ArrivalPointCode: r.ArrivalPoint})
	}
	return c, true
}

func (v *seedValidator) times(where string, in []string) []int {
	out := make([]int, 0, len(in))
	for _, s := range in {
		m, ok := rules.ParseHHMM(s)
		if !ok {
			v.fail("%s: departure %q is not HH:MM", where, s)
			continue
		}
		out = append(out, m)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func dateString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.DateOnly)
	return &s
}
