package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
)

var _ out.IGeocoder = (*GeocodingClient)(nil)

// GeocodingClient calls the Geocoding API in the configured language, biased to Vietnam (a name that exists in several
// countries means the Vietnamese one; anything else is found where it is). It uses the same API key as Places (the
// Geocoding API must be enabled for it). Callers reserve the call first (reserveGoogleCall).
type GeocodingClient struct {
	httpClient *http.Client
	apiKey     string
	endpoint   string
	language   string
}

func NewGeocodingClient(cfg *configs.Config) out.IGeocoder {
	g := cfg.GooglePlaces
	return &GeocodingClient{httpClient: &http.Client{Timeout: g.Timeout}, apiKey: g.APIKey, endpoint: g.GeocodingBaseURL, language: g.LanguageCode}
}

func (c *GeocodingClient) Enabled() bool { return c.apiKey != "" && c.endpoint != "" }

func (c *GeocodingClient) Geocode(ctx context.Context, query string) (*out.GeocodeResult, error) {
	return c.get(ctx, url.Values{"address": {query}, "region": {"vn"}})
}

func (c *GeocodingClient) GeocodePlace(ctx context.Context, placeID string) (*out.GeocodeResult, error) {
	return c.get(ctx, url.Values{"place_id": {placeID}})
}

type geocodeResponse struct {
	Status       string `json:"status"`
	ErrorMessage string `json:"error_message"`
	Results      []struct {
		PlaceID           string   `json:"place_id"`
		Types             []string `json:"types"`
		AddressComponents []struct {
			LongName  string   `json:"long_name"`
			ShortName string   `json:"short_name"`
			Types     []string `json:"types"`
		} `json:"address_components"`
		Geometry struct {
			Location latLng `json:"location"`
			Viewport struct {
				Northeast latLng `json:"northeast"`
				Southwest latLng `json:"southwest"`
			} `json:"viewport"`
		} `json:"geometry"`
	} `json:"results"`
}

type latLng struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func (c *GeocodingClient) get(ctx context.Context, params url.Values) (*out.GeocodeResult, error) {
	if !c.Enabled() {
		return nil, out.ErrNotConfigured
	}
	params.Set("language", c.language)
	params.Set("key", c.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, out.NetworkError(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, out.NetworkError(err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &out.GoogleError{Code: fmt.Sprintf("HTTP_%d", resp.StatusCode), Limited: resp.StatusCode == http.StatusTooManyRequests}
	}
	return parseGeocode(body)
}

func parseGeocode(body []byte) (*out.GeocodeResult, error) {
	var r geocodeResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("geocoding: %w", err)
	}
	switch r.Status {
	case "OK":
	case "ZERO_RESULTS", "NOT_FOUND":
		return nil, nil
	default: // OVER_QUERY_LIMIT, REQUEST_DENIED (e.g. API not enabled for the key), INVALID_REQUEST…
		return nil, &out.GoogleError{
			Code:    r.Status,
			Limited: r.Status == "OVER_QUERY_LIMIT" || r.Status == "OVER_DAILY_LIMIT",
			Err:     errors.New(r.ErrorMessage),
		}
	}
	if len(r.Results) == 0 {
		return nil, nil
	}
	g := r.Results[0]
	res := &out.GeocodeResult{
		PlaceID: g.PlaceID, Types: g.Types,
		Center: entity.GeoPoint{Lat: g.Geometry.Location.Lat, Lng: g.Geometry.Location.Lng},
		Viewport: entity.GeoBounds{
			Low:  entity.GeoPoint{Lat: g.Geometry.Viewport.Southwest.Lat, Lng: g.Geometry.Viewport.Southwest.Lng},
			High: entity.GeoPoint{Lat: g.Geometry.Viewport.Northeast.Lat, Lng: g.Geometry.Viewport.Northeast.Lng},
		},
	}
	for _, comp := range g.AddressComponents {
		if res.Name == "" && slices.ContainsFunc(comp.Types, func(t string) bool { return slices.Contains(g.Types, t) }) {
			res.Name = comp.LongName
		}
		if slices.Contains(comp.Types, "administrative_area_level_1") {
			res.Province = comp.LongName
		}
		if slices.Contains(comp.Types, "country") && isCountryCode(comp.ShortName) {
			res.CountryCode = comp.ShortName
		}
	}
	if res.Name == "" && len(g.AddressComponents) > 0 {
		res.Name = g.AddressComponents[0].LongName
	}
	res.Name = capitalizeFirst(strings.TrimSpace(res.Name))
	return res, nil
}

// capitalizeFirst: Google writes some names in lower case ("đảo Côn Sơn"); titles start with a capital.
func capitalizeFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// isCountryCode: a country's short name is its ISO code in practice, but Google does not promise it.
func isCountryCode(s string) bool {
	return len(s) == 2 && s[0] >= 'A' && s[0] <= 'Z' && s[1] >= 'A' && s[1] <= 'Z'
}
