package timezone

import "testing"

func TestNearest(t *testing.T) {
	tests := []struct {
		name, country string
		lat, lng      float64
		want          string
	}{
		{"one zone", "TH", 13.7563, 100.5018, "Asia/Bangkok"},
		{"city-state", "SG", 1.3521, 103.8198, "Asia/Singapore"},
		{"far from the zone's main city", "JP", 43.0618, 141.3545, "Asia/Tokyo"},
		{"several zones: east", "US", 40.7128, -74.0060, "America/New_York"},
		{"several zones: west", "US", 37.7749, -122.4194, "America/Los_Angeles"},
		{"southern hemisphere", "AU", -33.8688, 151.2093, "Australia/Sydney"},
		{"across the border stays in its country", "MY", 1.4927, 103.7414, "Asia/Kuala_Lumpur"},
		{"unknown country", "", 48.8566, 2.3522, "Europe/Paris"},
		{"country missing from the table", "QQ", 48.8566, 2.3522, "Europe/Paris"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Nearest(tt.country, tt.lat, tt.lng); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestZoneTabIsFullyRead(t *testing.T) {
	if n := len(zones()); n < 400 {
		t.Fatalf("only %d zones parsed", n)
	}
	for _, z := range zones() {
		if z.lat < -90 || z.lat > 90 || z.lng < -180 || z.lng > 180 {
			t.Fatalf("bad position: %+v", z)
		}
	}
}

func TestValid(t *testing.T) {
	for name, want := range map[string]bool{"America/New_York": true, "": false, "Local": false, "Mars/Olympus": false} {
		if Valid(name) != want {
			t.Errorf("Valid(%q) = %v", name, !want)
		}
	}
}
