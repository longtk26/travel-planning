package dto

import "time"

type ListPlacesQueryDto struct {
	Lang     string   `form:"lang" binding:"omitempty,oneof=vi en"`
	Q        string   `form:"q" binding:"max=100"` // name search, diacritic-insensitive
	Category string   `form:"category" binding:"omitempty,oneof=attraction food cafe viewpoint market nightlife nature"`
	Tags     string   `form:"tags" binding:"max=200"` // comma-separated; place must have all of them
	Area     string   `form:"area" binding:"max=100"`
	PriceMax *int64   `form:"price_max" binding:"omitempty,min=0"`
	OpenNow  bool     `form:"open_now"`
	Sort     string   `form:"sort" binding:"omitempty,oneof=score distance price"`
	Lat      *float64 `form:"lat" binding:"omitempty,min=-90,max=90"`
	Lng      *float64 `form:"lng" binding:"omitempty,min=-180,max=180"`
	Page     int      `form:"page" binding:"omitempty,min=1"`
	PageSize int      `form:"page_size" binding:"omitempty,min=1,max=50"`
}

type PhotoQueryDto struct {
	MaxWidth int `form:"max_width" binding:"omitempty,min=100,max=1600"`
}

type GeoPointDto struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// AttributionDto must be rendered next to Google-sourced content (rating, hours, photos).
type AttributionDto struct {
	Provider string `json:"provider"`
	Required bool   `json:"required"`
}

type PlaceCardDto struct {
	ID                   string          `json:"id"`
	Name                 string          `json:"name"`
	Category             string          `json:"category"`
	Tags                 []string        `json:"tags"`
	Area                 *string         `json:"area"`
	Rating               *float64        `json:"rating"`
	UserRatingCount      *int            `json:"user_rating_count"`
	SuggestedDurationMin *int            `json:"suggested_duration_min"`
	TicketPriceVnd       *int64          `json:"ticket_price_vnd"`
	AvgSpendVnd          *int64          `json:"avg_spend_vnd"`
	Location             *GeoPointDto    `json:"location"`
	DistanceM            *float64        `json:"distance_m,omitempty"`
	OpenNow              *bool           `json:"open_now"`
	Score                *float64        `json:"score"`
	PhotoURL             *string         `json:"photo_url"`
	Attribution          *AttributionDto `json:"attribution"`
}

type PageMetaDto struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type PlacePageDto struct {
	Items []PlaceCardDto `json:"items"`
	Meta  PageMetaDto    `json:"meta"`
}

type AuthorAttributionDto struct {
	DisplayName string `json:"display_name"`
	URI         string `json:"uri"`
}

type PhotoDto struct {
	URL                string                 `json:"url"`
	WidthPx            int                    `json:"width_px"`
	HeightPx           int                    `json:"height_px"`
	AuthorAttributions []AuthorAttributionDto `json:"author_attributions"`
}

type OpeningHoursDto struct {
	WeekdayDescriptions []string `json:"weekday_descriptions"`
	OpenNow             *bool    `json:"open_now"`
}

type DestinationRefDto struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type PlaceDetailDto struct {
	ID                   string            `json:"id"`
	Name                 string            `json:"name"`
	Category             string            `json:"category"`
	Tags                 []string          `json:"tags"`
	Area                 *string           `json:"area"`
	Address              *string           `json:"address"`
	Destination          DestinationRefDto `json:"destination"`
	Rating               *float64          `json:"rating"`
	UserRatingCount      *int              `json:"user_rating_count"`
	PriceLevel           *string           `json:"price_level"`
	OpeningHours         *OpeningHoursDto  `json:"opening_hours"`
	TicketPriceVnd       *int64            `json:"ticket_price_vnd"`
	AvgSpendVnd          *int64            `json:"avg_spend_vnd"`
	SuggestedDurationMin *int              `json:"suggested_duration_min"`
	BestTimeOfDay        *string           `json:"best_time_of_day"`
	EditorialNote        *string           `json:"editorial_note"`
	Location             *GeoPointDto      `json:"location"`
	Photos               []PhotoDto        `json:"photos"`
	GooglePlaceID        *string           `json:"google_place_id"` // for the Maps Embed API iframe on the detail page
	GoogleMapsURL        *string           `json:"google_maps_url"`
	Attribution          *AttributionDto   `json:"attribution"`
}

// PlaceImportRowDto is one parsed row of a curated place CSV (E1-S3).
type PlaceImportRowDto struct {
	Line                 int
	Name                 string
	GooglePlaceID        string
	Query                string
	Category             string
	Tags                 []string
	SuggestedDurationMin *int
	BestTimeOfDay        string
	TicketPriceVnd       *int64
	AvgSpendVnd          *int64
	Area                 string
	Address              string
	EditorialNoteVi      string
	EditorialNoteEn      string
	EditorialBoost       int
}

type RowErrorDto struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type ImportResultDto struct {
	Created     int           `json:"created"`
	Updated     int           `json:"updated"`
	Skipped     int           `json:"skipped"`
	GoogleCalls int           `json:"google_calls"`
	Errors      []RowErrorDto `json:"errors"`
	Warnings    []string      `json:"warnings"`
}

// DiscoveryResultDto reports one discovery run (places found on Google per destination).
type DiscoveryResultDto struct {
	Destinations   []DestinationDiscoveryDto `json:"destinations"`
	GoogleCalls    int                       `json:"google_calls"`
	StoppedByQuota string                    `json:"stopped_by_quota,omitempty"`
}

type DestinationDiscoveryDto struct {
	Slug    string `json:"slug"`
	Skipped string `json:"skipped,omitempty"` // e.g. "fresh" when discovered recently
	Found   int    `json:"found"`
	Created int    `json:"created"`
	Updated int    `json:"updated"`
}

type SyncResultDto struct {
	Checked        int    `json:"checked"`
	Refreshed      int    `json:"refreshed"`
	NotFound       int    `json:"not_found"`
	Failed         int    `json:"failed"`
	Hidden         int    `json:"hidden_closed_permanently"`
	Purged         int    `json:"purged_expired_snapshots"`
	GoogleCalls    int    `json:"google_calls"`
	StoppedByQuota string `json:"stopped_by_quota,omitempty"` // why the run stopped early to avoid charges
}

type GoogleSKUUsageDto struct {
	SKU          string `json:"sku"`
	MonthCalls   int    `json:"month_calls"`
	MonthlyCap   int    `json:"monthly_cap"` // 0 = no cap
	Remaining    *int   `json:"remaining"`   // nil when uncapped
	TodayCalls   int    `json:"today_calls"`
	MonthRefused int    `json:"month_refused"` // calls not made because a limit was reached
	TodayRefused int    `json:"today_refused"`
	// BlockedBy is the limit that refuses calls right now: "monthly", "daily" or "".
	BlockedBy string `json:"blocked_by"`
}

// GoogleDailyBudgetDto: SKUs of one family ("places", "geocoding") share a daily budget.
type GoogleDailyBudgetDto struct {
	Family string `json:"family"`
	Calls  int    `json:"calls"`
	Budget int    `json:"budget"` // 0 = no limit
}

type GoogleUsageReportDto struct {
	BillingMonth  string                 `json:"billing_month"` // YYYY-MM, Google billing timezone (Pacific)
	BillingDay    string                 `json:"billing_day"`
	DayResetsAt   time.Time              `json:"day_resets_at"`
	MonthResetsAt time.Time              `json:"month_resets_at"`
	Enabled       bool                   `json:"enabled"` // an API key is configured
	SKUs          []GoogleSKUUsageDto    `json:"skus"`
	DailyBudgets  []GoogleDailyBudgetDto `json:"daily_budgets"`
}

type GoogleDayDto struct {
	Day     string `json:"day"`
	SKU     string `json:"sku"`
	Calls   int    `json:"calls"`
	Refused int    `json:"refused"`
}

type GoogleCallGroupDto struct {
	Purpose string `json:"purpose"`
	SKU     string `json:"sku"`
	Calls   int    `json:"calls"`
	Failed  int    `json:"failed"`
	AvgMs   int    `json:"avg_ms"`
}

type GoogleFailureDto struct {
	SKU       string    `json:"sku"`
	Purpose   string    `json:"purpose"`
	Outcome   string    `json:"outcome"`
	ErrorCode string    `json:"error_code"`
	Count     int       `json:"count"`
	LastAt    time.Time `json:"last_at"`
}

// GoogleActivityDto is the detail behind the report: history, what the calls were for, and what failed.
type GoogleActivityDto struct {
	History  []GoogleDayDto       `json:"history"`
	Purposes []GoogleCallGroupDto `json:"purposes"` // this billing month
	Failures []GoogleFailureDto   `json:"failures"` // last 7 days
}
