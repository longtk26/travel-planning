package rules

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/longtk26/travel-planning/backend/app/modules/discovery/domain/entity"
	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// NormalizeTags trims, lowercases and de-duplicates tags, dropping empty ones. Never returns nil.
func NormalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag != "" && !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}
	return out
}

// ValidateCuratedPlace checks the curated fields required before a place can be published (E1-S3).
// The name is checked separately because it may be filled from Google during import.
func ValidateCuratedPlace(p *entity.Place) error {
	var errs []error
	if !p.Category.IsValid() {
		errs = append(errs, fmt.Errorf("category %q is not valid (allowed: %v)", p.Category, entity.AllCategories))
	}
	if len(p.Tags) == 0 {
		errs = append(errs, errors.New("at least one tag is required"))
	}
	if p.EditorialBoost < -2 || p.EditorialBoost > 2 {
		errs = append(errs, errors.New("editorial_boost must be between -2 and 2"))
	}
	if p.BestTimeOfDay != nil && !p.BestTimeOfDay.IsValid() {
		errs = append(errs, fmt.Errorf("best_time_of_day %q is not valid", *p.BestTimeOfDay))
	}
	if p.SuggestedDurationMin != nil && *p.SuggestedDurationMin <= 0 {
		errs = append(errs, errors.New("suggested_duration_min must be positive"))
	}
	if p.TicketPriceVnd != nil && *p.TicketPriceVnd < 0 {
		errs = append(errs, errors.New("ticket_price_vnd must not be negative"))
	}
	if p.AvgSpendVnd != nil && *p.AvgSpendVnd < 0 {
		errs = append(errs, errors.New("avg_spend_vnd must not be negative"))
	}
	return errors.Join(errs...)
}

func RequirePlaceName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name is required (or a google_place_id/query that resolves on Google)")
	}
	return nil
}

func ValidateDestination(d *entity.Destination) error {
	var errs []error
	if !slugPattern.MatchString(d.Slug) {
		errs = append(errs, fmt.Errorf("slug %q must be lowercase kebab-case", d.Slug))
	}
	if !slugPattern.MatchString(d.SlugEn) {
		errs = append(errs, fmt.Errorf("slug_en %q must be lowercase kebab-case", d.SlugEn))
	}
	if strings.TrimSpace(d.Name.Vi) == "" {
		errs = append(errs, errors.New("name.vi is required"))
	}
	if !d.Status.IsValid() {
		errs = append(errs, fmt.Errorf("status %q is not valid", d.Status))
	}
	// An area across the 180° meridian has low.lng > high.lng (its width is then counted around the globe).
	width := d.Bounds.High.Lng - d.Bounds.Low.Lng
	if width < 0 {
		width += 360
	}
	if d.Bounds.Low.Lat >= d.Bounds.High.Lat || width <= 0 || width > 180 {
		errs = append(errs, errors.New("bounds.low must be south-west of bounds.high"))
	}
	for _, m := range d.BestMonths {
		if m < 1 || m > 12 {
			errs = append(errs, fmt.Errorf("best_months contains invalid month %d", m))
		}
	}
	for _, w := range d.TypicalWeather {
		if w.Month < 1 || w.Month > 12 {
			errs = append(errs, fmt.Errorf("typical_weather contains invalid month %d", w.Month))
		}
	}
	if d.HeroImageURL != "" {
		// Free-licence photos (Wikimedia Commons) must credit the author and licence wherever they are shown.
		c := d.HeroImageCredit
		if c == nil || strings.TrimSpace(c.Author) == "" || strings.TrimSpace(c.License) == "" || c.SourceURL == "" {
			errs = append(errs, errors.New("hero_image_credit (author, license, source_url) is required with hero_image_url"))
		}
	}
	if d.BudgetPerDayMinVnd < 0 || d.BudgetPerDayMaxVnd < d.BudgetPerDayMinVnd {
		errs = append(errs, errors.New("budget_per_day_vnd must satisfy 0 <= min <= max"))
	}
	return errors.Join(errs...)
}

// DestinationSearchKey joins normalised names so "da lat", "Đà Lạt" and "dalat" all match by substring.
// The separator never appears in a normalised query, so matches cannot span two names.
func DestinationSearchKey(d *entity.Destination) string {
	return strings.Join([]string{
		textnorm.SearchKey(d.Name.Vi),
		textnorm.SearchKey(d.Name.En),
		textnorm.SearchKey(d.SlugEn),
	}, "|")
}
