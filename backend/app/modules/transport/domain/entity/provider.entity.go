package entity

import "time"

type ProviderType string

const (
	ProviderBusOperator     ProviderType = "bus_operator"
	ProviderAirline         ProviderType = "airline"
	ProviderTrain           ProviderType = "train"
	ProviderFerry           ProviderType = "ferry"
	ProviderBookingPlatform ProviderType = "booking_platform" // e.g. Vexere
	ProviderMotorbikeRental ProviderType = "motorbike_rental"
	ProviderCarRental       ProviderType = "car_rental" // self-drive
	ProviderCarWithDriver   ProviderType = "car_with_driver"
	ProviderTaxi            ProviderType = "taxi"
	ProviderRideHailing     ProviderType = "ride_hailing"
)

func (t ProviderType) IsValid() bool {
	switch t {
	case ProviderBusOperator, ProviderAirline, ProviderTrain, ProviderFerry, ProviderBookingPlatform,
		ProviderMotorbikeRental, ProviderCarRental, ProviderCarWithDriver, ProviderTaxi, ProviderRideHailing:
		return true
	}
	return false
}

// IsRental reports whether the provider belongs in the rental directory (E3-S3).
func (t ProviderType) IsRental() bool {
	return t == ProviderMotorbikeRental || t == ProviderCarRental || t == ProviderCarWithDriver
}

type ProviderSource string

const (
	SourceCurated ProviderSource = "curated"
	SourceGoogle  ProviderSource = "google" // discovered by Text Search; name, phone and rating live in the snapshot
)

// Provider is a transport company: curated (nationwide operators, apps) or discovered on Google (rental shops).
type Provider struct {
	ID              string
	Slug            string  // curated only
	DestinationID   *string // nil = nationwide
	Source          ProviderSource
	Type            ProviderType
	Name            string // curated only
	Phone           string
	Zalo            string
	Website         string
	BookingURL      string
	AppURL          string // app deep link; "{name}" is replaced by the drop-off name
	IOSStoreURL     string
	AndroidStoreURL string
	GooglePlaceID   *string
	DeliversToHotel *bool
	Deposit         LocalizedText
	PriceMinVnd     *int64
	PriceMaxVnd     *int64
	PriceUnit       PriceUnit
	Note            LocalizedText
	Verified        bool
	Hidden          bool
	Verification
	Snapshot *ProviderSnapshot // Google content, only while unexpired
}

// DisplayName is the curated name, else the Google name.
func (p *Provider) DisplayName() string {
	if p.Name != "" {
		return p.Name
	}
	if p.Snapshot != nil {
		return p.Snapshot.Name
	}
	return ""
}

// ContactPhone is the curated phone, else the Google one.
func (p *Provider) ContactPhone() string {
	if p.Phone != "" {
		return p.Phone
	}
	if p.Snapshot != nil {
		return p.Snapshot.Phone
	}
	return ""
}

// ProviderSnapshot is Google content about a discovered provider; read only while ExpiresAt > now.
type ProviderSnapshot struct {
	Name            string
	Address         string
	Phone           string
	Website         string
	MapsURI         string
	Rating          *float64
	UserRatingCount *int
	FetchedAt       time.Time
	ExpiresAt       time.Time
}
