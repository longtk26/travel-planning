package entity

// Origins with curated intercity routes (the trip wizard's departure cities, minus "other").
const (
	OriginHCM   = "hcm"
	OriginHanoi = "hanoi"
)

func IsRouteOrigin(o string) bool { return o == OriginHCM || o == OriginHanoi }

type IntercityMode string

const (
	ModeSleeperBus IntercityMode = "sleeper_bus"
	ModeLimousine  IntercityMode = "limousine"
	ModeFlight     IntercityMode = "flight"
	ModeTrain      IntercityMode = "train"
	ModeFerry      IntercityMode = "ferry"
	ModeCombo      IntercityMode = "combo" // several legs, e.g. fly to Đà Nẵng then a car to Hội An
)

var IntercityModes = []IntercityMode{ModeFlight, ModeLimousine, ModeSleeperBus, ModeTrain, ModeFerry, ModeCombo}

// Pros and cons are codes the UI translates.
var (
	RoutePros = []string{"cheapest", "fastest", "saves_hotel_night", "comfortable", "door_to_door", "scenic", "frequent", "city_center_dropoff"}
	RouteCons = []string{"long_ride", "airport_transfer", "book_ahead_peak", "few_departures", "weather_dependent", "winding_pass", "transfer_needed"}
)

// IntercityRoute is a curated way to travel from an origin city to a destination (E3-S1). Values are one way and
// per person; the return trip uses the same route reversed with DeparturesBack.
type IntercityRoute struct {
	ID             string
	Slug           string
	Origin         string
	DestinationID  string
	Mode           IntercityMode
	Title          LocalizedText // combos only
	DurationMin    int           // departure point to the arrival point
	DeparturesOut  []int         // typical departure minutes from the origin
	DeparturesBack []int         // typical departure minutes from the destination
	PriceMinVnd    int64
	PriceMaxVnd    int64
	ArrivalPointID *string
	Pickup         LocalizedText
	Pros           []string
	Cons           []string
	ProviderSlugs  []string
	Note           LocalizedText
	Position       int
	Verification
}

type ArrivalKind string

const (
	ArrivalAirport      ArrivalKind = "airport"
	ArrivalBusStation   ArrivalKind = "bus_station"
	ArrivalTrainStation ArrivalKind = "train_station"
	ArrivalDropOff      ArrivalKind = "drop_off"
	ArrivalPier         ArrivalKind = "pier"
)

func (k ArrivalKind) IsValid() bool {
	switch k {
	case ArrivalAirport, ArrivalBusStation, ArrivalTrainStation, ArrivalDropOff, ArrivalPier:
		return true
	}
	return false
}

type TransferMode string

const (
	TransferShuttleBus      TransferMode = "shuttle_bus"
	TransferOperatorShuttle TransferMode = "operator_shuttle" // the bus company's free transfer van
	TransferTaxi            TransferMode = "taxi"
	TransferRideHailing     TransferMode = "ride_hailing"
	TransferHotelPickup     TransferMode = "hotel_pickup"
	TransferWalk            TransferMode = "walk"
)

func (m TransferMode) IsValid() bool {
	switch m {
	case TransferShuttleBus, TransferOperatorShuttle, TransferTaxi, TransferRideHailing, TransferHotelPickup, TransferWalk:
		return true
	}
	return false
}

type PriceUnit string

const (
	PerPerson  PriceUnit = "per_person"
	PerVehicle PriceUnit = "per_vehicle"
	PerDay     PriceUnit = "per_day"
	PerKm      PriceUnit = "per_km"
	PerTrip    PriceUnit = "per_trip"
)

// Transfer is one way from an arrival point to the town center / hotels (E3-S5).
type Transfer struct {
	Mode        TransferMode  `json:"mode"`
	Minutes     int           `json:"minutes"`
	PriceMinVnd int64         `json:"price_min_vnd"`
	PriceMaxVnd int64         `json:"price_max_vnd"`
	PriceUnit   PriceUnit     `json:"price_unit"` // per_person | per_vehicle
	Note        LocalizedText `json:"note"`
}

// ArrivalPoint is where intercity travellers arrive: airport, bus/train station, limousine drop-off, pier.
type ArrivalPoint struct {
	ID            string
	DestinationID string
	Code          string
	Kind          ArrivalKind
	Name          LocalizedText
	Location      GeoPoint
	Transfers     []Transfer // the first one is the default
	Position      int
}
