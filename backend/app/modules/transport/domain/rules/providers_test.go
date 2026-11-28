package rules

import "testing"

func TestDialNumberAndZalo(t *testing.T) {
	cases := map[string]string{"+84 90 123 4567": "0901234567", "0263 3822 222": "02633822222", "1900 6067": "19006067", "": ""}
	for in, want := range cases {
		if got := DialNumber(in); got != want {
			t.Errorf("DialNumber(%q) = %q, want %q", in, got, want)
		}
	}
	if got := ZaloURL("", "090 123 4567"); got != "https://zalo.me/0901234567" {
		t.Errorf("mobile zalo = %q", got)
	}
	if got := ZaloURL("", "0263 3822 222"); got != "" {
		t.Errorf("landline must not get a Zalo link, got %q", got)
	}
	if got := ZaloURL("0912000111", "1900 6067"); got != "https://zalo.me/0912000111" {
		t.Errorf("explicit zalo = %q", got)
	}
}

func TestAcceptBusiness(t *testing.T) {
	if AcceptBusiness(false, "", "car_rental") {
		t.Error("no phone: cannot contact")
	}
	if AcceptBusiness(false, "0901234567", "hotel") {
		t.Error("hotels are not rental shops")
	}
	if AcceptBusiness(true, "0901234567", "car_rental") {
		t.Error("closed permanently")
	}
	if !AcceptBusiness(false, "0901234567", "car_rental") {
		t.Error("a car rental with a phone is accepted")
	}
}

func TestProviderScorePrefersManyReviews(t *testing.T) {
	r5, r46 := 5.0, 4.6
	n3, n800 := 3, 800
	if ProviderScore(false, &r5, &n3) >= ProviderScore(false, &r46, &n800) {
		t.Error("5.0 with 3 reviews must not beat 4.6 with 800")
	}
	if ProviderScore(false, &r46, &n800) >= ProviderScore(true, nil, nil) {
		t.Error("verified providers come first")
	}
}
