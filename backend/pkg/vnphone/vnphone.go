// Package vnphone normalises Vietnamese phone numbers for tel: and Zalo links.
package vnphone

import "strings"

// Dial keeps the digits of a Vietnamese phone number in national form ("+84 90 123 4567" → "0901234567").
// Returns "" when there are too few digits to call.
func Dial(phone string) string {
	var b strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	if strings.HasPrefix(d, "84") && len(d) >= 11 {
		d = "0" + d[2:]
	}
	if len(d) < 4 {
		return ""
	}
	return d
}

// IsMobile reports whether a national number is a Vietnamese mobile (Zalo accounts are tied to these).
func IsMobile(dial string) bool {
	if len(dial) != 10 || dial[0] != '0' {
		return false
	}
	switch dial[1] {
	case '3', '5', '7', '8', '9':
		return true
	}
	return false
}

// ZaloURL is the zalo.me chat link for an explicit Zalo number, else for a mobile phone; "" when neither.
func ZaloURL(zalo, phone string) string {
	if d := Dial(zalo); d != "" {
		return "https://zalo.me/" + d
	}
	if d := Dial(phone); IsMobile(d) {
		return "https://zalo.me/" + d
	}
	return ""
}
