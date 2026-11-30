// Package textnorm builds diacritic-insensitive search keys for Vietnamese text.
package textnorm

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var dStroke = strings.NewReplacer("đ", "d", "Đ", "D")

// SearchKey lowercases s, strips Vietnamese diacritics and drops everything except a-z and 0-9,
// so "Đà Lạt", "da lat" and "dalat" all become "dalat".
func SearchKey(s string) string {
	s = dStroke.Replace(s)
	stripped, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), s)
	if err != nil {
		stripped = s
	}

	var b strings.Builder
	for _, r := range strings.ToLower(stripped) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// IsLatin reports whether every letter and digit of s survives SearchKey ("São Paulo" does; "東京" and "København" do
// not, so their keys would be empty or name something else).
func IsLatin(s string) bool {
	for _, r := range norm.NFD.String(dStroke.Replace(s)) {
		if (unicode.IsLetter(r) || unicode.IsDigit(r)) && SearchKey(string(r)) == "" {
			return false
		}
	}
	return true
}

// Slug makes a URL slug: no diacritics, lowercase, words joined by "-" ("Bến Tre" → "ben-tre", "TP. Hồ Chí Minh" →
// "tp-ho-chi-minh"). Returns "" when nothing usable is left.
func Slug(s string) string {
	s = dStroke.Replace(s)
	stripped, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), s)
	if err != nil {
		stripped = s
	}
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(stripped) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
	}
	out := b.String()
	if len(out) > 80 {
		out = strings.TrimRight(out[:80], "-")
	}
	return out
}
