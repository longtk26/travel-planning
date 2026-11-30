package google

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/rs/zerolog"
	"golang.org/x/time/rate"
)

const (
	// Fixed Place Details field mask (E1-S4); keep it minimal to control cost.
	detailsFieldMask = "rating,userRatingCount,regularOpeningHours,location,priceLevel,photos,businessStatus"
	searchFieldMask  = "places.id,places.displayName,places.formattedAddress,places.rating,places.userRatingCount," +
		"places.regularOpeningHours,places.location,places.priceLevel,places.photos,places.businessStatus," +
		"places.primaryType,places.types,places.timeZone" // timeZone is a Pro field: no dearer than the rest (Enterprise)
	// Businesses (Epic 3 rental providers, Epic 4 stays): contact fields instead of hours/photos; still the Text
	// Search Enterprise SKU (phone, website, rating and price level all sit in that tier).
	businessFieldMask = "places.id,places.displayName,places.formattedAddress,places.nationalPhoneNumber," +
		"places.internationalPhoneNumber,places.websiteUri,places.googleMapsUri,places.rating,places.userRatingCount," +
		"places.businessStatus,places.primaryType,places.types,places.location,places.priceLevel"
	maxResponseBytes = 4 << 20
)

var _ out.IGooglePlacesProvider = (*PlacesClient)(nil)

// PlacesClient talks to Google Places API (New) with client-side rate limiting and
// exponential backoff on 429 / 5xx / network errors.
type PlacesClient struct {
	httpClient   *http.Client
	apiKey       string
	baseURL      string
	languageCode string
	limiter      *rate.Limiter
	maxRetries   int
	backoffBase  time.Duration
	logger       zerolog.Logger
}

func NewPlacesClient(cfg *configs.Config, logger zerolog.Logger) out.IGooglePlacesProvider {
	g := cfg.GooglePlaces
	qps := g.QPS
	if qps <= 0 {
		qps = 5
	}
	return &PlacesClient{
		httpClient:   &http.Client{Timeout: g.Timeout},
		apiKey:       g.APIKey,
		baseURL:      strings.TrimRight(g.BaseURL, "/"),
		languageCode: g.LanguageCode,
		limiter:      rate.NewLimiter(rate.Limit(qps), 1),
		maxRetries:   max(g.MaxRetries, 0),
		backoffBase:  500 * time.Millisecond,
		logger:       logger,
	}
}

func (c *PlacesClient) Enabled() bool {
	return c.apiKey != ""
}

func (c *PlacesClient) SearchText(ctx context.Context, query string, area out.SearchArea, maxResults int) ([]out.PlaceDetails, error) {
	if !c.Enabled() {
		return nil, out.ErrNotConfigured
	}
	var resp struct {
		Places []place `json:"places"`
	}
	if err := c.do(ctx, http.MethodPost, c.baseURL+"/places:searchText", searchFieldMask, c.searchBody(query, area, maxResults), &resp); err != nil {
		return nil, err
	}
	results := make([]out.PlaceDetails, 0, len(resp.Places))
	for _, p := range resp.Places {
		results = append(results, p.toDetails(p.ID))
	}
	return results, nil
}

func (c *PlacesClient) SearchBusinesses(ctx context.Context, query string, area out.SearchArea, maxResults int) ([]out.BusinessDetails, error) {
	if !c.Enabled() {
		return nil, out.ErrNotConfigured
	}
	var resp struct {
		Places []place `json:"places"`
	}
	if err := c.do(ctx, http.MethodPost, c.baseURL+"/places:searchText", businessFieldMask, c.searchBody(query, area, maxResults), &resp); err != nil {
		return nil, err
	}
	results := make([]out.BusinessDetails, 0, len(resp.Places))
	for _, p := range resp.Places {
		results = append(results, p.toBusiness())
	}
	return results, nil
}

func (c *PlacesClient) searchBody(query string, area out.SearchArea, maxResults int) map[string]any {
	bounds := area.Bounds
	body := map[string]any{
		"textQuery":    query,
		"languageCode": c.languageCode,
		"pageSize":     min(max(maxResults, 1), 20),
		"locationRestriction": map[string]any{
			"rectangle": map[string]any{
				"low":  map[string]float64{"latitude": bounds.Low.Lat, "longitude": bounds.Low.Lng},
				"high": map[string]float64{"latitude": bounds.High.Lat, "longitude": bounds.High.Lng},
			},
		},
	}
	if area.Region != "" {
		body["regionCode"] = area.Region
	}
	return body
}

func (c *PlacesClient) GetPlaceDetails(ctx context.Context, googlePlaceID string) (*out.PlaceDetails, error) {
	if !c.Enabled() {
		return nil, out.ErrNotConfigured
	}
	endpoint := c.baseURL + "/places/" + url.PathEscape(googlePlaceID) + "?languageCode=" + url.QueryEscape(c.languageCode)
	var p place
	if err := c.do(ctx, http.MethodGet, endpoint, detailsFieldMask, nil, &p); err != nil {
		return nil, err
	}
	details := p.toDetails(googlePlaceID)
	return &details, nil
}

func (c *PlacesClient) GetPhotoURI(ctx context.Context, photoName string, maxWidthPx int) (string, error) {
	if !c.Enabled() {
		return "", out.ErrNotConfigured
	}
	if !strings.HasPrefix(photoName, "places/") || strings.Contains(photoName, "..") {
		return "", fmt.Errorf("google places: invalid photo name %q", photoName)
	}
	endpoint := c.baseURL + "/" + photoName + "/media?skipHttpRedirect=true&maxWidthPx=" + strconv.Itoa(maxWidthPx)
	var resp struct {
		PhotoURI string `json:"photoUri"`
	}
	if err := c.do(ctx, http.MethodGet, endpoint, "", nil, &resp); err != nil {
		return "", err
	}
	if resp.PhotoURI == "" {
		return "", &out.GoogleError{Code: "EMPTY_RESPONSE", Err: errors.New("no photoUri")}
	}
	return resp.PhotoURI, nil
}

func apiError(status int, body []byte) error {
	return &out.GoogleError{
		Code: fmt.Sprintf("HTTP_%d", status), Limited: status == http.StatusTooManyRequests,
		Err: errors.New(truncate(string(body), 300)),
	}
}

func (c *PlacesClient) do(ctx context.Context, method, endpoint, fieldMask string, body, dst any) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.backoffBase << (attempt - 1)
			delay += time.Duration(rand.Int64N(int64(delay)/2 + 1)) // jitter
			// Every attempt counts against our limits, so a retry is reserved like a first call.
			if err := out.AllowRetry(ctx); err != nil {
				return fmt.Errorf("not retried: %w", err)
			}
			c.logger.Warn().Err(lastErr).Int("attempt", attempt).Dur("delay", delay).Msg("Retrying Google Places request")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}

		retry, err := c.attempt(ctx, method, endpoint, fieldMask, payload, dst)
		if err == nil || !retry {
			return err
		}
		lastErr = err
	}
	return fmt.Errorf("google places: giving up after %d attempts: %w", c.maxRetries+1, lastErr)
}

func (c *PlacesClient) attempt(ctx context.Context, method, endpoint, fieldMask string, payload []byte, dst any) (retry bool, err error) {
	var reqBody io.Reader = http.NoBody
	if payload != nil {
		reqBody = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
	if err != nil {
		return false, err
	}
	req.Header.Set("X-Goog-Api-Key", c.apiKey)
	if fieldMask != "" {
		req.Header.Set("X-Goog-FieldMask", fieldMask)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ctx.Err() == nil, out.NetworkError(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return true, out.NetworkError(err)
	}

	switch {
	case resp.StatusCode == http.StatusOK:
		return false, json.Unmarshal(data, dst)
	case resp.StatusCode == http.StatusNotFound:
		return false, out.ErrPlaceNotFound
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return true, apiError(resp.StatusCode, data)
	default:
		return false, apiError(resp.StatusCode, data)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ---------- Google response shapes ----------

type place struct {
	ID          string `json:"id"`
	DisplayName *struct {
		Text string `json:"text"`
	} `json:"displayName"`
	FormattedAddress    string        `json:"formattedAddress"`
	NationalPhone       string        `json:"nationalPhoneNumber"`
	InternationalPhone  string        `json:"internationalPhoneNumber"`
	WebsiteURI          string        `json:"websiteUri"`
	GoogleMapsURI       string        `json:"googleMapsUri"`
	PrimaryType         string        `json:"primaryType"`
	Types               []string      `json:"types"`
	Rating              *float64      `json:"rating"`
	UserRatingCount     *int          `json:"userRatingCount"`
	PriceLevel          *string       `json:"priceLevel"`
	BusinessStatus      *string       `json:"businessStatus"`
	RegularOpeningHours *openingHours `json:"regularOpeningHours"`
	Location            *struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
	TimeZone *struct {
		ID string `json:"id"`
	} `json:"timeZone"`
	Photos []struct {
		Name               string `json:"name"`
		WidthPx            int    `json:"widthPx"`
		HeightPx           int    `json:"heightPx"`
		AuthorAttributions []struct {
			DisplayName string `json:"displayName"`
			URI         string `json:"uri"`
			PhotoURI    string `json:"photoUri"`
		} `json:"authorAttributions"`
	} `json:"photos"`
}

type openingHours struct {
	Periods []struct {
		Open  point  `json:"open"`
		Close *point `json:"close"`
	} `json:"periods"`
	WeekdayDescriptions []string `json:"weekdayDescriptions"`
}

type point struct {
	Day    int `json:"day"`
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

func (p place) toDetails(placeID string) out.PlaceDetails {
	d := out.PlaceDetails{
		PlaceID:          placeID,
		FormattedAddress: p.FormattedAddress,
		Rating:           p.Rating,
		UserRatingCount:  p.UserRatingCount,
		PriceLevel:       p.PriceLevel,
		BusinessStatus:   p.BusinessStatus,
		Photos:           []entity.PhotoRef{},
		PrimaryType:      p.PrimaryType,
		Types:            p.Types,
	}
	if p.DisplayName != nil {
		d.DisplayName = p.DisplayName.Text
	}
	if p.TimeZone != nil {
		d.TimeZone = p.TimeZone.ID
	}
	if p.Location != nil {
		d.Location = &entity.GeoPoint{Lat: p.Location.Latitude, Lng: p.Location.Longitude}
	}
	if oh := p.RegularOpeningHours; oh != nil {
		hours := &entity.OpeningHours{WeekdayDescriptions: oh.WeekdayDescriptions}
		for _, period := range oh.Periods {
			op := entity.OpeningPeriod{Open: entity.DayTime(period.Open)}
			if period.Close != nil {
				closeAt := entity.DayTime(*period.Close)
				op.Close = &closeAt
			}
			hours.Periods = append(hours.Periods, op)
		}
		d.OpeningHours = hours
	}
	for _, photo := range p.Photos {
		ref := entity.PhotoRef{Name: photo.Name, WidthPx: photo.WidthPx, HeightPx: photo.HeightPx}
		for _, a := range photo.AuthorAttributions {
			ref.AuthorAttributions = append(ref.AuthorAttributions, entity.AuthorAttribution(a))
		}
		d.Photos = append(d.Photos, ref)
	}
	return d
}

func (p place) toBusiness() out.BusinessDetails {
	b := out.BusinessDetails{
		PlaceID:            p.ID,
		FormattedAddress:   p.FormattedAddress,
		NationalPhone:      p.NationalPhone,
		InternationalPhone: p.InternationalPhone,
		Website:            p.WebsiteURI,
		MapsURI:            p.GoogleMapsURI,
		Rating:             p.Rating,
		UserRatingCount:    p.UserRatingCount,
		BusinessStatus:     p.BusinessStatus,
		PrimaryType:        p.PrimaryType,
		Types:              p.Types,
		PriceLevel:         p.PriceLevel,
	}
	if p.DisplayName != nil {
		b.DisplayName = p.DisplayName.Text
	}
	if p.Location != nil {
		b.Location = &entity.GeoPoint{Lat: p.Location.Latitude, Lng: p.Location.Longitude}
	}
	return b
}
