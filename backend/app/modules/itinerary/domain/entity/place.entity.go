package entity

// Place categories (mirrors the discovery module).
const (
	CategoryAttraction = "attraction"
	CategoryFood       = "food"
	CategoryCafe       = "cafe"
	CategoryViewpoint  = "viewpoint"
	CategoryMarket     = "market"
	CategoryNightlife  = "nightlife"
	CategoryNature     = "nature"
)

// WeeklyInterval is an opening interval in minutes since Sunday 00:00 (local to the destination): [Open, Close).
type WeeklyInterval struct {
	Open  int
	Close int
}

// PlaceFacts is what planning needs to know about a catalog place, read live (never persisted here).
type PlaceFacts struct {
	ID             string
	GooglePlaceID  *string
	Name           string
	Category       string
	Tags           []string
	DurationMin    int    // suggested visit length, defaulted by category when unknown
	BestTimeOfDay  string // morning | afternoon | evening | night | any | ""
	TicketPriceVnd *int64
	AvgSpendVnd    *int64
	Area           string
	EditorialNote  LocalizedText
	Score          float64
	Eligible       bool
	Hidden         bool
	Location       *GeoPoint
	Hours          []WeeklyInterval // nil = unknown (treated as open)
	PriceLevel     *string
	Rating         *float64
	RatingCount    *int
}

func (p *PlaceFacts) HasTag(tag string) bool {
	for _, t := range p.Tags {
		if t == tag {
			return true
		}
	}
	return false
}
