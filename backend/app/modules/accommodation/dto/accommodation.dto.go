package dto

type LocalizedSeedDto struct {
	Vi string `json:"vi"`
	En string `json:"en"`
}

// AccommodationSeedDto is seeds/accommodation.json: curated areas (E4-S1). APPROXIMATE content, review before launch.
type AccommodationSeedDto struct {
	Destinations []DestinationAreasSeedDto `json:"destinations"`
}

type DestinationAreasSeedDto struct {
	Destination string        `json:"destination"`
	Areas       []AreaSeedDto `json:"areas"`
}

type AreaSeedDto struct {
	Code          string              `json:"code"`
	Name          LocalizedSeedDto    `json:"name"`
	Description   LocalizedSeedDto    `json:"description"`
	Lat           float64             `json:"lat"`
	Lng           float64             `json:"lng"`
	RadiusKm      float64             `json:"radius_km"`
	Pros          []string            `json:"pros"`
	Cons          []string            `json:"cons"`
	Types         []string            `json:"types"`
	PricePerNight map[string][2]int64 `json:"price_per_night"` // tier → [min, max], double room
}

type AreaSeedResultDto struct {
	Destinations int `json:"destinations"`
	Areas        int `json:"areas"`
	Removed      int `json:"removed"`
}

type StayDiscoveryRowDto struct {
	Destination string `json:"destination"`
	Status      string `json:"status"` // discovered | skipped_fresh | quota_reached | failed | disabled
	Calls       int    `json:"calls"`
	Found       int    `json:"found"`
	Created     int    `json:"created"`
	Rejected    int    `json:"rejected"`
	Error       string `json:"error,omitempty"`
}

type StayDiscoveryResultDto struct {
	Enabled        bool                  `json:"enabled"`
	Destinations   []StayDiscoveryRowDto `json:"destinations"`
	ExpiredDeleted int64                 `json:"expired_snapshots_deleted"`
	StoppedByQuota bool                  `json:"stopped_by_quota"`
}

// StayQueryDto filters the public "where to stay" page.
type StayQueryDto struct {
	Budget string `form:"budget" binding:"omitempty,oneof=budget mid premium"`
	Party  int    `form:"party" binding:"omitempty,min=1,max=30"`
	Area   string `form:"area" binding:"omitempty,max=60"`
	Type   string `form:"type" binding:"omitempty,oneof=hotel homestay villa hostel resort glamping"`
	Lang   string `form:"lang" binding:"omitempty,oneof=vi en"`
}

// BookQueryDto is the tracked booking redirect.
type BookQueryDto struct {
	Channel  string `form:"channel" binding:"required,oneof=agoda booking traveloka"`
	CheckIn  string `form:"checkin" binding:"omitempty,datetime=2006-01-02"`
	CheckOut string `form:"checkout" binding:"omitempty,datetime=2006-01-02"`
	Adults   int    `form:"adults" binding:"omitempty,min=1,max=30"`
	Rooms    int    `form:"rooms" binding:"omitempty,min=1,max=30"`
	Trip     string `form:"trip" binding:"omitempty,uuid"`
	Lang     string `form:"lang" binding:"omitempty,oneof=vi en"`
}
