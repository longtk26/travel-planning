package google

import "testing"

func TestParseGeocode(t *testing.T) {
	body := []byte(`{"status":"OK","results":[{"place_id":"ChIJbentre","types":["locality","political"],
		"address_components":[
			{"long_name":"Bến Tre","types":["locality","political"]},
			{"long_name":"Bến Tre","types":["administrative_area_level_1","political"]},
			{"long_name":"Việt Nam","types":["country","political"]}],
		"geometry":{"location":{"lat":10.24,"lng":106.37},
			"viewport":{"northeast":{"lat":10.30,"lng":106.42},"southwest":{"lat":10.19,"lng":106.31}}}}]}`)
	r, err := parseGeocode(body)
	if err != nil || r == nil {
		t.Fatalf("parse: %v", err)
	}
	if r.PlaceID != "ChIJbentre" || r.Name != "Bến Tre" || r.Province != "Bến Tre" || r.Center.Lat != 10.24 ||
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
