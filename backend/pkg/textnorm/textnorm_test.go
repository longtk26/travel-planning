package textnorm

import "testing"

func TestSearchKey(t *testing.T) {
	cases := map[string]string{
		"Đà Lạt":        "dalat",
		"da lat":        "dalat",
		"dalat":         "dalat",
		"  ĐÀ LẠT  ":    "dalat",
		"Hội An":        "hoian",
		"Phú Quốc":      "phuquoc",
		"Thác Datanla":  "thacdatanla",
		"Hồ Xuân Hương": "hoxuanhuong",
		"Chợ đêm 24/7":  "chodem247",
		"":              "",
	}
	for in, want := range cases {
		if got := SearchKey(in); got != want {
			t.Errorf("SearchKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Bến Tre":         "ben-tre",
		"TP. Hồ Chí Minh": "tp-ho-chi-minh",
		"  Đảo Lý Sơn!! ": "dao-ly-son",
		"Côn Đảo, Bà Rịa": "con-dao-ba-ria",
		"東京":              "",
	}
	for in, want := range cases {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}
