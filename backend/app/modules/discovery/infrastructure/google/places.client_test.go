package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
	"github.com/rs/zerolog"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *PlacesClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := &configs.Config{GooglePlaces: configs.GooglePlacesConfig{
		APIKey: "test-key", BaseURL: srv.URL, LanguageCode: "vi", QPS: 1000, MaxRetries: 2, Timeout: 5 * time.Second,
	}}
	c := NewPlacesClient(cfg, zerolog.Nop()).(*PlacesClient)
	c.backoffBase = time.Millisecond
	return c
}

func TestGetPlaceDetailsUsesFixedFieldMaskAndParsesResponse(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Goog-FieldMask"); got != detailsFieldMask {
			t.Errorf("field mask = %q", got)
		}
		if r.Header.Get("X-Goog-Api-Key") != "test-key" {
			t.Error("missing API key header")
		}
		if r.URL.Path != "/places/ChIJabc" || r.URL.Query().Get("languageCode") != "vi" {
			t.Errorf("unexpected URL %s", r.URL)
		}
		_, _ = w.Write([]byte(`{
			"rating": 4.6, "userRatingCount": 1234, "businessStatus": "OPERATIONAL", "priceLevel": "PRICE_LEVEL_MODERATE",
			"location": {"latitude": 11.94, "longitude": 108.44},
			"regularOpeningHours": {"periods": [{"open": {"day": 1, "hour": 7, "minute": 0}, "close": {"day": 1, "hour": 17, "minute": 30}}],
				"weekdayDescriptions": ["Thứ Hai: 07:00–17:30"]},
			"photos": [{"name": "places/ChIJabc/photos/p1", "widthPx": 1200, "heightPx": 800,
				"authorAttributions": [{"displayName": "An", "uri": "https://maps.google.com/u/1"}]}]
		}`))
	})

	d, err := c.GetPlaceDetails(context.Background(), "ChIJabc")
	if err != nil {
		t.Fatal(err)
	}
	if d.PlaceID != "ChIJabc" || *d.Rating != 4.6 || *d.UserRatingCount != 1234 || *d.BusinessStatus != "OPERATIONAL" {
		t.Fatalf("unexpected details %+v", d)
	}
	if d.Location == nil || d.Location.Lat != 11.94 {
		t.Fatalf("location = %+v", d.Location)
	}
	wantPeriod := entity.OpeningPeriod{Open: entity.DayTime{Day: 1, Hour: 7}, Close: &entity.DayTime{Day: 1, Hour: 17, Minute: 30}}
	if got := d.OpeningHours.Periods[0]; got.Open != wantPeriod.Open || *got.Close != *wantPeriod.Close {
		t.Fatalf("period = %+v", got)
	}
	if len(d.Photos) != 1 || d.Photos[0].AuthorAttributions[0].DisplayName != "An" {
		t.Fatalf("photos = %+v", d.Photos)
	}
}

func TestGetPlaceDetailsMapsNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	if _, err := c.GetPlaceDetails(context.Background(), "gone"); !errors.Is(err, out.ErrPlaceNotFound) {
		t.Fatalf("err = %v, want ErrPlaceNotFound", err)
	}
}

func TestRetriesTransientErrorsWithBackoff(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"rating": 4.1}`))
	})
	d, err := c.GetPlaceDetails(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 || *d.Rating != 4.1 {
		t.Fatalf("calls = %d, rating = %v", calls.Load(), d.Rating)
	}
}

func TestGivesUpAfterMaxRetriesAndDoesNotRetryClientErrors(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	})
	if _, err := c.GetPlaceDetails(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
	if calls.Load() != 3 { // 1 attempt + 2 retries
		t.Fatalf("calls = %d, want 3", calls.Load())
	}

	calls.Store(0)
	c400 := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	})
	if _, err := c400.GetPlaceDetails(context.Background(), "x"); err == nil || calls.Load() != 1 {
		t.Fatalf("400 must fail without retry: err=%v calls=%d", err, calls.Load())
	}
}

func TestSearchTextRestrictsToBounds(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/places:searchText" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		rect := body["locationRestriction"].(map[string]any)["rectangle"].(map[string]any)
		if rect["low"].(map[string]any)["latitude"].(float64) != 11.85 || body["textQuery"] != "Hồ Xuân Hương" || body["pageSize"].(float64) != 10 || body["regionCode"] != "TH" {
			t.Errorf("unexpected body %v", body)
		}
		_, _ = w.Write([]byte(`{"places": [{"id": "ChIJlake", "displayName": {"text": "Hồ Xuân Hương"}, "rating": 4.5, "userRatingCount": 30000, "primaryType": "lake", "types": ["lake", "tourist_attraction"], "timeZone": {"id": "Asia/Bangkok"}}]}`))
	})
	results, err := c.SearchText(context.Background(), "Hồ Xuân Hương", out.SearchArea{Region: "TH", Bounds: entity.GeoBounds{
		Low: entity.GeoPoint{Lat: 11.85, Lng: 108.33}, High: entity.GeoPoint{Lat: 12.08, Lng: 108.58},
	}}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].PlaceID != "ChIJlake" || results[0].DisplayName != "Hồ Xuân Hương" || results[0].PrimaryType != "lake" || len(results[0].Types) != 2 || results[0].TimeZone != "Asia/Bangkok" {
		t.Fatalf("results = %+v", results)
	}
}

func TestSearchTextWithoutACountryHasNoRegion(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if region, ok := body["regionCode"]; ok {
			t.Errorf("regionCode = %v", region)
		}
		_, _ = w.Write([]byte(`{}`))
	})
	if _, err := c.SearchText(context.Background(), "x", out.SearchArea{}, 10); err != nil {
		t.Fatal(err)
	}
}

func TestDisabledWithoutAPIKey(t *testing.T) {
	c := NewPlacesClient(&configs.Config{}, zerolog.Nop())
	if c.Enabled() {
		t.Fatal("client without key must be disabled")
	}
	if _, err := c.GetPlaceDetails(context.Background(), "x"); !errors.Is(err, out.ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
}

func TestRetriesAskTheGateFirst(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	limit := errors.New("limit")
	asked := 0
	_, err := c.GetPlaceDetails(out.WithRetryGate(context.Background(), func() error {
		asked++
		if asked == 2 {
			return limit
		}
		return nil
	}), "x")
	if !errors.Is(err, limit) || calls.Load() != 2 || asked != 2 {
		t.Fatalf("err = %v after %d calls, asked %d times", err, calls.Load(), asked)
	}
}

func TestGoogleErrorsAreShortCodes(t *testing.T) {
	for status, limited := range map[int]bool{403: false, 429: true, 500: false} {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) })
		_, err := c.GetPlaceDetails(context.Background(), "x")
		var ge *out.GoogleError
		if !errors.As(err, &ge) || ge.Code != fmt.Sprintf("HTTP_%d", status) || ge.Limited != limited {
			t.Errorf("%d: %v", status, err)
		}
	}
}
