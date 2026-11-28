package entity

// LocalMode is how the group gets around at the destination (E3-S2).
type LocalMode string

const (
	LocalRideHailing     LocalMode = "ride_hailing"
	LocalTaxi            LocalMode = "taxi"
	LocalMotorbikeRental LocalMode = "motorbike_rental"
	LocalCarWithDriver   LocalMode = "car_with_driver"
)

var LocalModes = []LocalMode{LocalMotorbikeRental, LocalRideHailing, LocalTaxi, LocalCarWithDriver}

func (m LocalMode) IsValid() bool {
	switch m {
	case LocalRideHailing, LocalTaxi, LocalMotorbikeRental, LocalCarWithDriver:
		return true
	}
	return false
}

// PerLeg reports whether the mode is paid per ride (otherwise per day).
func (m LocalMode) PerLeg() bool { return m == LocalRideHailing || m == LocalTaxi }

type Vehicle string

const (
	VehicleBike      Vehicle = "bike"      // motorbike taxi (GrabBike, Xanh SM Bike, beBike)
	VehicleMotorbike Vehicle = "motorbike" // rented scooter, 2 people
	VehicleCar4      Vehicle = "car_4"
	VehicleCar7      Vehicle = "car_7"
	VehicleVan16     Vehicle = "van_16"
	VehicleCoach29   Vehicle = "coach_29"
	VehicleCoach45   Vehicle = "coach_45"
)

// Seats is how many travellers a vehicle carries.
func (v Vehicle) Seats() int {
	switch v {
	case VehicleBike:
		return 1
	case VehicleMotorbike:
		return 2
	case VehicleCar4:
		return 4
	case VehicleCar7:
		return 7
	case VehicleVan16:
		return 15 // 16 seats incl. the driver
	case VehicleCoach29:
		return 28
	case VehicleCoach45:
		return 44
	}
	return 0
}

func (v Vehicle) IsValid() bool { return v.Seats() > 0 }

// Requirements and warnings are codes the UI translates.
var (
	LocalRequirements   = []string{"driving_licence_a1", "helmet", "id_deposit", "cash_deposit", "book_ahead"}
	DestinationWarnings = []string{"steep_passes", "foggy_passes", "heavy_traffic", "flooding_rainy_season",
		"typhoon_season", "long_distances", "island_roads", "strong_sun"}
)

// LocalOption is a curated price for one local mode and vehicle at a destination. Per-km options (ride-hailing,
// taxi) also carry a minimum fare per ride.
type LocalOption struct {
	DestinationID string
	Mode          LocalMode
	Vehicle       Vehicle
	PriceUnit     PriceUnit // per_km | per_day
	PriceMinVnd   int64
	PriceMaxVnd   int64
	MinFareVnd    int64
	Requirements  []string
	Note          LocalizedText
	Verification
}

// Profile is what a destination is like to get around: warnings, rainy season, walkability and which ride-hailing
// apps and taxi brands (curated providers) operate there.
type Profile struct {
	DestinationID  string
	Warnings       []string
	RainyMonths    []int
	WalkableCenter bool
	ProviderSlugs  []string
	Note           LocalizedText
}
