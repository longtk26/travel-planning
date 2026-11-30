package mapper

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/models"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	"github.com/longtk26/travel-planning/backend/pkg/jsonb"
	"github.com/longtk26/travel-planning/backend/pkg/vntime"
)

const googleMapsProvider = "Google Maps"

type DiscoveryMapper struct{}

func NewDiscoveryMapper() *DiscoveryMapper {
	return &DiscoveryMapper{}
}

// ---------- Destination: model <-> entity ----------

func (m *DiscoveryMapper) DestinationModelToEntity(d *models.Destination) *entity.Destination {
	return &entity.Destination{
		ID:                 d.ID,
		Slug:               d.Slug,
		SlugEn:             d.SlugEn,
		Name:               entity.LocalizedText{Vi: d.NameVi, En: d.NameEn},
		Tagline:            entity.LocalizedText{Vi: d.TaglineVi, En: d.TaglineEn},
		Intro:              entity.LocalizedText{Vi: d.IntroVi, En: d.IntroEn},
		Province:           d.Province,
		Center:             entity.GeoPoint{Lat: d.CenterLat, Lng: d.CenterLng},
		Bounds:             entity.GeoBounds{Low: entity.GeoPoint{Lat: d.BoundsLowLat, Lng: d.BoundsLowLng}, High: entity.GeoPoint{Lat: d.BoundsHighLat, Lng: d.BoundsHighLng}},
		RadiusKm:           d.RadiusKm,
		HeroImageURL:       d.HeroImageURL,
		HeroImageCredit:    creditFromModel(d.HeroImageCredit),
		BestMonths:         nonNil(d.BestMonths.Data),
		TypicalWeather:     nonNil(d.TypicalWeather.Data),
		TopAreas:           nonNil(d.TopAreas.Data),
		BudgetPerDayMinVnd: d.BudgetPerDayMinVnd,
		BudgetPerDayMaxVnd: d.BudgetPerDayMaxVnd,
		Status:             entity.DestinationStatus(d.Status),
		Origin:             entity.DestinationOrigin(d.Origin),
		CountryCode:        d.CountryCode,
		TimeZone:           d.TimeZone,
		SortOrder:          d.SortOrder,
		SearchKey:          d.SearchKey,
		PlacesDiscoveredAt: d.PlacesDiscoveredAt,
		PlaceCount:         d.PlaceCount,

		GoogleTimeZone:          d.GoogleTimeZone,
		GoogleTimeZoneExpiresAt: d.GoogleTimeZoneExpiresAt,
	}
}

func (m *DiscoveryMapper) DestinationEntityToModel(d *entity.Destination) models.Destination {
	return models.Destination{
		ID:                 d.ID,
		Slug:               d.Slug,
		SlugEn:             d.SlugEn,
		NameVi:             d.Name.Vi,
		NameEn:             d.Name.En,
		TaglineVi:          d.Tagline.Vi,
		TaglineEn:          d.Tagline.En,
		IntroVi:            d.Intro.Vi,
		IntroEn:            d.Intro.En,
		Province:           d.Province,
		CenterLat:          d.Center.Lat,
		CenterLng:          d.Center.Lng,
		BoundsLowLat:       d.Bounds.Low.Lat,
		BoundsLowLng:       d.Bounds.Low.Lng,
		BoundsHighLat:      d.Bounds.High.Lat,
		BoundsHighLng:      d.Bounds.High.Lng,
		RadiusKm:           d.RadiusKm,
		HeroImageURL:       d.HeroImageURL,
		HeroImageCredit:    creditToModel(d.HeroImageCredit),
		BestMonths:         jsonb.Of(nonNil(d.BestMonths)),
		TypicalWeather:     jsonb.Of(nonNil(d.TypicalWeather)),
		TopAreas:           jsonb.Of(nonNil(d.TopAreas)),
		BudgetPerDayMinVnd: d.BudgetPerDayMinVnd,
		BudgetPerDayMaxVnd: d.BudgetPerDayMaxVnd,
		Status:             string(d.Status),
		Origin:             originOrCurated(d.Origin),
		CountryCode:        d.CountryCode,
		TimeZone:           d.TimeZone,
		SearchKey:          d.SearchKey,
		SortOrder:          d.SortOrder,
	}
}

func (m *DiscoveryMapper) DestinationSeedToEntity(s *dto.DestinationSeedDto) *entity.Destination {
	return &entity.Destination{
		Slug:               strings.TrimSpace(s.Slug),
		SlugEn:             strings.TrimSpace(s.SlugEn),
		Name:               s.Name,
		Tagline:            s.Tagline,
		Intro:              s.Intro,
		Province:           s.Province,
		Center:             s.Center,
		Bounds:             s.Bounds,
		RadiusKm:           s.RadiusKm,
		HeroImageURL:       s.HeroImageURL,
		HeroImageCredit:    s.HeroImageCredit,
		BestMonths:         nonNil(s.BestMonths),
		TypicalWeather:     nonNil(s.TypicalWeather),
		TopAreas:           nonNil(s.TopAreas),
		BudgetPerDayMinVnd: s.BudgetPerDay.MinVnd,
		BudgetPerDayMaxVnd: s.BudgetPerDay.MaxVnd,
		Status:             entity.DestinationStatus(s.Status),
		SortOrder:          s.SortOrder,
		CountryCode:        entity.CountryVietnam, // curated destinations are all Vietnamese
		TimeZone:           vntime.Location.String(),
	}
}

// ---------- Place: model <-> entity ----------

func (m *DiscoveryMapper) PlaceModelToEntity(p *models.Place) *entity.Place {
	place := &entity.Place{
		ID:                   p.ID,
		DestinationID:        p.DestinationID,
		Source:               entity.PlaceSource(p.Source),
		GooglePlaceID:        p.GooglePlaceID,
		Name:                 p.Name,
		SearchKey:            p.SearchKey,
		Category:             entity.PlaceCategory(p.Category),
		Tags:                 nonNil(p.Tags.Data),
		SuggestedDurationMin: p.SuggestedDurationMin,
		TicketPriceVnd:       p.TicketPriceVnd,
		AvgSpendVnd:          p.AvgSpendVnd,
		Area:                 p.Area,
		Address:              p.Address,
		EditorialNote:        entity.LocalizedText{Vi: deref(p.EditorialNoteVi), En: deref(p.EditorialNoteEn)},
		EditorialBoost:       p.EditorialBoost,
		Hidden:               p.Hidden,
		NeedsReview:          p.NeedsReview,
		ReviewReason:         p.ReviewReason,
	}
	if p.BestTimeOfDay != nil {
		t := entity.TimeOfDay(*p.BestTimeOfDay)
		place.BestTimeOfDay = &t
	}
	if p.ScoreComputedAt != nil {
		place.Score = &entity.PlaceScore{
			Rating:         p.ScoreRating,
			ReviewCount:    deref(p.ScoreReviewCount),
			MeanRating:     deref(p.ScoreMeanRating),
			Confidence:     deref(p.ScoreConfidence),
			WeightedRating: deref(p.WeightedRating),
			EditorialBoost: p.EditorialBoost,
			Final:          deref(p.Score),
			Eligible:       p.Eligible,
			ComputedAt:     *p.ScoreComputedAt,
		}
	}
	if p.Snapshot != nil {
		place.Snapshot = m.SnapshotModelToEntity(p.Snapshot)
	}
	return place
}

// PlaceEntityToModel maps curated fields only; scores and the snapshot are written separately.
func (m *DiscoveryMapper) PlaceEntityToModel(p *entity.Place) models.Place {
	model := models.Place{
		ID:                   p.ID,
		DestinationID:        p.DestinationID,
		Source:               string(p.Source),
		GooglePlaceID:        p.GooglePlaceID,
		Name:                 p.Name,
		SearchKey:            p.SearchKey,
		Category:             string(p.Category),
		Tags:                 jsonb.Of(nonNil(p.Tags)),
		SuggestedDurationMin: p.SuggestedDurationMin,
		TicketPriceVnd:       p.TicketPriceVnd,
		AvgSpendVnd:          p.AvgSpendVnd,
		Area:                 p.Area,
		Address:              p.Address,
		EditorialNoteVi:      optional(p.EditorialNote.Vi),
		EditorialNoteEn:      optional(p.EditorialNote.En),
		EditorialBoost:       p.EditorialBoost,
		Hidden:               p.Hidden,
		NeedsReview:          p.NeedsReview,
		ReviewReason:         p.ReviewReason,
	}
	if p.BestTimeOfDay != nil {
		t := string(*p.BestTimeOfDay)
		model.BestTimeOfDay = &t
	}
	return model
}

func (m *DiscoveryMapper) ImportRowToPlace(row *dto.PlaceImportRowDto, destinationID string) *entity.Place {
	place := &entity.Place{
		DestinationID:        destinationID,
		Source:               entity.SourceCurated,
		GooglePlaceID:        optional(strings.TrimSpace(row.GooglePlaceID)),
		Name:                 strings.TrimSpace(row.Name),
		Category:             entity.PlaceCategory(strings.ToLower(strings.TrimSpace(row.Category))),
		SuggestedDurationMin: row.SuggestedDurationMin,
		TicketPriceVnd:       row.TicketPriceVnd,
		AvgSpendVnd:          row.AvgSpendVnd,
		Area:                 optional(strings.TrimSpace(row.Area)),
		Address:              optional(strings.TrimSpace(row.Address)),
		EditorialNote:        entity.LocalizedText{Vi: strings.TrimSpace(row.EditorialNoteVi), En: strings.TrimSpace(row.EditorialNoteEn)},
		EditorialBoost:       row.EditorialBoost,
	}
	if t := strings.ToLower(strings.TrimSpace(row.BestTimeOfDay)); t != "" {
		tod := entity.TimeOfDay(t)
		place.BestTimeOfDay = &tod
	}
	return place
}

// ---------- Snapshot: model <-> entity ----------

func (m *DiscoveryMapper) SnapshotModelToEntity(s *models.PlaceGoogleSnapshot) *entity.GoogleSnapshot {
	snap := &entity.GoogleSnapshot{
		Rating:          s.Rating,
		UserRatingCount: s.UserRatingCount,
		PriceLevel:      s.PriceLevel,
		BusinessStatus:  s.BusinessStatus,
		OpeningHours:    s.OpeningHours.Data,
		Photos:          nonNil(s.Photos.Data),
		FetchedAt:       s.FetchedAt,
		ExpiresAt:       s.ExpiresAt,
	}
	if s.Lat != nil && s.Lng != nil {
		snap.Location = &entity.GeoPoint{Lat: *s.Lat, Lng: *s.Lng}
	}
	return snap
}

func (m *DiscoveryMapper) SnapshotEntityToModel(placeID string, s *entity.GoogleSnapshot) models.PlaceGoogleSnapshot {
	model := models.PlaceGoogleSnapshot{
		PlaceID:         placeID,
		Rating:          s.Rating,
		UserRatingCount: s.UserRatingCount,
		PriceLevel:      s.PriceLevel,
		BusinessStatus:  s.BusinessStatus,
		OpeningHours:    jsonb.Of(s.OpeningHours),
		Photos:          jsonb.Of(nonNil(s.Photos)),
		FetchedAt:       s.FetchedAt,
		ExpiresAt:       s.ExpiresAt,
	}
	if s.Location != nil {
		model.Lat, model.Lng = &s.Location.Lat, &s.Location.Lng
	}
	return model
}

// ---------- Entity -> DTO ----------

func (m *DiscoveryMapper) DestinationToCard(d *entity.Destination, lang entity.Lang) dto.DestinationCardDto {
	return dto.DestinationCardDto{
		ID:              d.ID,
		Slug:            d.Slug,
		SlugEn:          d.SlugEn,
		Name:            d.Name.In(lang),
		Tagline:         d.Tagline.In(lang),
		Province:        d.Province,
		HeroImageURL:    d.HeroImageURL,
		HeroImageCredit: d.HeroImageCredit,
		BestMonths:      nonNil(d.BestMonths),
		Status:          string(d.Status),
		Origin:          originOrCurated(d.Origin),
		CountryCode:     d.CountryCode,
		PlaceCount:      d.PlaceCount,
		Center:          dto.GeoPointDto{Lat: d.Center.Lat, Lng: d.Center.Lng},
		RadiusKm:        d.RadiusKm,
	}
}

func (m *DiscoveryMapper) DestinationToOverview(d *entity.Destination, lang entity.Lang, topPlaces []dto.PlaceCardDto) dto.DestinationOverviewDto {
	weather := make([]dto.MonthlyWeatherDto, 0, len(d.TypicalWeather))
	for _, w := range d.TypicalWeather {
		weather = append(weather, dto.MonthlyWeatherDto{
			Month: w.Month, TempMinC: w.TempMinC, TempMaxC: w.TempMaxC, RainfallMm: w.RainfallMm, Note: w.Note.In(lang),
		})
	}
	areas := make([]dto.AreaDto, 0, len(d.TopAreas))
	for _, a := range d.TopAreas {
		areas = append(areas, dto.AreaDto{Name: a.Name.In(lang), Description: a.Description.In(lang)})
	}
	canonical := d.Slug
	if lang == entity.LangEn {
		canonical = d.SlugEn
	}
	return dto.DestinationOverviewDto{
		ID:              d.ID,
		Slug:            d.Slug,
		SlugEn:          d.SlugEn,
		Name:            d.Name.In(lang),
		Tagline:         d.Tagline.In(lang),
		Intro:           d.Intro.In(lang),
		Province:        d.Province,
		HeroImageURL:    d.HeroImageURL,
		HeroImageCredit: d.HeroImageCredit,
		Center:          dto.GeoPointDto{Lat: d.Center.Lat, Lng: d.Center.Lng},
		BestMonths:      nonNil(d.BestMonths),
		TypicalWeather:  weather,
		TopAreas:        areas,
		BudgetPerDay:    dto.BudgetDto{MinVnd: d.BudgetPerDayMinVnd, MaxVnd: d.BudgetPerDayMaxVnd},
		TopPlaces:       nonNil(topPlaces),
		Seo: dto.SeoDto{
			Title:         d.Name.In(lang),
			Description:   d.Tagline.In(lang),
			CanonicalSlug: canonical,
			Alternates:    map[string]string{string(entity.LangVi): d.Slug, string(entity.LangEn): d.SlugEn},
		},
		Origin:      originOrCurated(d.Origin),
		CountryCode: d.CountryCode,
		PrepState:   string(entity.PrepReady),
	}
}

func (m *DiscoveryMapper) PlaceToCard(p *entity.Place, openNow *bool, distanceM *float64) dto.PlaceCardDto {
	card := dto.PlaceCardDto{
		ID:                   p.ID,
		Name:                 p.Name,
		Category:             string(p.Category),
		Tags:                 nonNil(p.Tags),
		Area:                 p.Area,
		SuggestedDurationMin: p.SuggestedDurationMin,
		TicketPriceVnd:       p.TicketPriceVnd,
		AvgSpendVnd:          p.AvgSpendVnd,
		DistanceM:            distanceM,
		OpenNow:              openNow,
	}
	if p.Score != nil {
		score := p.Score.Final
		card.Score = &score
	}
	if s := p.Snapshot; s != nil {
		card.Rating = s.Rating
		card.UserRatingCount = s.UserRatingCount
		card.Location = geoPointDto(s.Location)
		card.Attribution = googleAttribution()
		if len(s.Photos) > 0 {
			u := PhotoPath(p.ID, 0)
			card.PhotoURL = &u
		}
	}
	return card
}

func (m *DiscoveryMapper) PlaceToDetail(p *entity.Place, d *entity.Destination, lang entity.Lang, openNow *bool) dto.PlaceDetailDto {
	detail := dto.PlaceDetailDto{
		ID:                   p.ID,
		Name:                 p.Name,
		Category:             string(p.Category),
		Tags:                 nonNil(p.Tags),
		Area:                 p.Area,
		Address:              p.Address,
		Destination:          dto.DestinationRefDto{ID: d.ID, Slug: d.Slug, Name: d.Name.In(lang)},
		TicketPriceVnd:       p.TicketPriceVnd,
		AvgSpendVnd:          p.AvgSpendVnd,
		SuggestedDurationMin: p.SuggestedDurationMin,
		EditorialNote:        optional(p.EditorialNote.In(lang)),
		Photos:               []dto.PhotoDto{},
	}
	if p.BestTimeOfDay != nil {
		t := string(*p.BestTimeOfDay)
		detail.BestTimeOfDay = &t
	}
	if p.GooglePlaceID != nil {
		u := GoogleMapsURL(p.Name, *p.GooglePlaceID)
		detail.GoogleMapsURL = &u
		detail.GooglePlaceID = p.GooglePlaceID
	}
	if s := p.Snapshot; s != nil {
		detail.Rating = s.Rating
		detail.UserRatingCount = s.UserRatingCount
		detail.PriceLevel = s.PriceLevel
		detail.Location = geoPointDto(s.Location)
		detail.Attribution = googleAttribution()
		if s.OpeningHours != nil {
			detail.OpeningHours = &dto.OpeningHoursDto{
				WeekdayDescriptions: nonNil(s.OpeningHours.WeekdayDescriptions),
				OpenNow:             openNow,
			}
		}
		for i, photo := range s.Photos {
			authors := make([]dto.AuthorAttributionDto, 0, len(photo.AuthorAttributions))
			for _, a := range photo.AuthorAttributions {
				authors = append(authors, dto.AuthorAttributionDto{DisplayName: a.DisplayName, URI: a.URI})
			}
			detail.Photos = append(detail.Photos, dto.PhotoDto{
				URL: PhotoPath(p.ID, i), WidthPx: photo.WidthPx, HeightPx: photo.HeightPx, AuthorAttributions: authors,
			})
		}
	}
	return detail
}

// PhotoPath is our proxy endpoint, so the Google API key never reaches the browser.
func PhotoPath(placeID string, index int) string {
	return fmt.Sprintf("/api/v1/places/%s/photos/%d", placeID, index)
}

// GoogleMapsURL builds a universal Maps link that opens the exact place via its place_id.
func GoogleMapsURL(name, googlePlaceID string) string {
	return "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(name) +
		"&query_place_id=" + url.QueryEscape(googlePlaceID)
}

func googleAttribution() *dto.AttributionDto {
	return &dto.AttributionDto{Provider: googleMapsProvider, Required: true}
}

func geoPointDto(p *entity.GeoPoint) *dto.GeoPointDto {
	if p == nil {
		return nil
	}
	return &dto.GeoPointDto{Lat: p.Lat, Lng: p.Lng}
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func creditFromModel(c *jsonb.JSONB[entity.ImageCredit]) *entity.ImageCredit {
	if c == nil || c.Data.Author == "" {
		return nil
	}
	credit := c.Data
	return &credit
}

func creditToModel(c *entity.ImageCredit) *jsonb.JSONB[entity.ImageCredit] {
	if c == nil {
		return nil
	}
	v := jsonb.Of(*c)
	return &v
}

func originOrCurated(o entity.DestinationOrigin) string {
	if o == "" {
		return string(entity.OriginCurated)
	}
	return string(o)
}
