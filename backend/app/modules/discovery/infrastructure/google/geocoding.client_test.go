package google

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	"github.com/longtk26/travel-planning/backend/configs"
)

func TestParseGeocode(t *testing.T) {
	body := []byte(`{"status":"OK","results":[{"place_id":"ChIJbentre","types":["locality","political"],
		"address_components":[
			{"long_name":"Bến Tre","types":["locality","political"]},
			{"long_name":"Bến Tre","types":["administrative_area_level_1","political"]},
			{"long_name":"Việt Nam","short_name":"VN","types":["country","political"]}],
		"geometry":{"location":{"lat":10.24,"lng":106.37},
			"viewport":{"northeast":{"lat":10.30,"lng":106.42},"southwest":{"lat":10.19,"lng":106.31}}}}]}`)
	r, err := parseGeocode(body)
	if err != nil || r == nil {
		t.Fatalf("parse: %v", err)
	}
	if r.PlaceID != "ChIJbentre" || r.Name != "Bến Tre" || r.Province != "Bến Tre" || r.CountryCode != "VN" || r.Center.Lat != 10.24 ||
		r.Viewport.Low.Lat != 10.19 || r.Viewport.High.Lng != 106.42 {
		t.Fatalf("result = %+v", r)
	}

	island := []byte(`{"status":"OK","results":[{"place_id":"g","types":["natural_feature"],
		"address_components":[{"long_name":"đảo Côn Sơn","types":["natural_feature"]}],"geometry":{"location":{"lat":8.7,"lng":106.6}}}]}`)
	if r, _ := parseGeocode(island); r == nil || r.Name != "Đảo Côn Sơn" {
		t.Fatalf("names start with a capital: %+v", r)
	}

	if r, err := parseGeocode([]byte(`{"status":"ZERO_RESULTS","results":[]}`)); r != nil || err != nil {
		t.Fatalf("nothing found is not an error: %+v %v", r, err)
	}
	if _, err := parseGeocode([]byte(`{"status":"REQUEST_DENIED","error_message":"This API is not activated"}`)); err == nil {
		t.Fatal("a denied key is an error")
	}
}

func TestGeocodeSearchesEverywhereButPrefersVietnam(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Has("components") || q.Get("region") != "vn" || q.Get("address") != "Bangkok" {
			t.Errorf("query = %v", q)
		}
		_, _ = w.Write([]byte(`{"status":"OK","results":[{"place_id":"g","types":["locality"],"address_components":[
			{"long_name":"Băng Cốc","types":["locality"]},{"long_name":"Thái Lan","short_name":"Thailand","types":["country"]}]}]}`))
	}))
	defer srv.Close()
	c := NewGeocodingClient(&configs.Config{GooglePlaces: configs.GooglePlacesConfig{APIKey: "k", GeocodingBaseURL: srv.URL, Timeout: time.Second}})
	res, err := c.Geocode(context.Background(), "Bangkok")
	if err != nil || res == nil || res.Name != "Băng Cốc" {
		t.Fatalf("result = %+v %v", res, err)
	}
	if res.CountryCode != "" {
		t.Fatalf("only ISO codes are kept: %q", res.CountryCode)
	}
}

// The key travels in the URL, and Go's HTTP errors print the URL.
func TestGeocodingErrorsNeverContainTheKeyOrTheQuery(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	defer slow.Close()
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) }))
	defer broken.Close()
	denied := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"OVER_QUERY_LIMIT"}`))
	}))
	defer denied.Close()
	for url, want := range map[string]string{slow.URL: "TIMEOUT", closed.URL: "NETWORK", broken.URL: "NETWORK", denied.URL: "OVER_QUERY_LIMIT"} {
		c := NewGeocodingClient(&configs.Config{GooglePlaces: configs.GooglePlacesConfig{APIKey: "s3cr3t-key", GeocodingBaseURL: url, Timeout: 50 * time.Millisecond}})
		_, err := c.Geocode(context.Background(), "private place")
		var ge *out.GoogleError
		if !errors.As(err, &ge) || ge.Code != want || ge.Limited != (want == "OVER_QUERY_LIMIT") {
			t.Fatalf("%v, want %s", err, want)
		}
		if msg := fmt.Sprintf("%v %+v", err, ge); strings.Contains(msg, "s3cr3t") || strings.Contains(msg, "private") {
			t.Fatalf("leaks: %s", msg)
		}
	}
}
