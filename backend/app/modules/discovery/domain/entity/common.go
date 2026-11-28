package entity

// Lang is a supported content language. Vietnamese is the default; English falls back to Vietnamese.
type Lang string

const (
	LangVi Lang = "vi"
	LangEn Lang = "en"
)

func ParseLang(s string) Lang {
	if s == string(LangEn) {
		return LangEn
	}
	return LangVi
}

// LocalizedText holds a content field in both languages (`_vi` / `_en` columns).
type LocalizedText struct {
	Vi string `json:"vi"`
	En string `json:"en"`
}

// In returns the text for lang, falling back to Vietnamese when the English text is empty.
func (t LocalizedText) In(lang Lang) string {
	if lang == LangEn && t.En != "" {
		return t.En
	}
	return t.Vi
}

type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// GeoBounds is a lat/lng rectangle (south-west = Low, north-east = High).
type GeoBounds struct {
	Low  GeoPoint `json:"low"`
	High GeoPoint `json:"high"`
}
