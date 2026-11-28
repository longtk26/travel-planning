// Mirrors the Go API views in backend/app/modules/transport/ports/in (Epic 3).
import type { TDestinationRef } from "@/features/trips/types";

export type TOrigin = "hcm" | "hanoi";
export type TIntercityMode = "flight" | "sleeper_bus" | "limousine" | "train" | "ferry" | "combo";
export type TTransferMode = "shuttle_bus" | "operator_shuttle" | "taxi" | "ride_hailing" | "hotel_pickup" | "walk";
export type TLocalMode = "motorbike_rental" | "ride_hailing" | "taxi" | "car_with_driver";
export type TVehicle = "bike" | "motorbike" | "car_4" | "car_7" | "van_16" | "coach_29" | "coach_45";
export type TProviderType =
  | "bus_operator"
  | "airline"
  | "train"
  | "ferry"
  | "booking_platform"
  | "motorbike_rental"
  | "car_rental"
  | "car_with_driver"
  | "taxi"
  | "ride_hailing";
export type TRentalType = "motorbike_rental" | "car_with_driver" | "car_rental";

export type TPriceRange = { min: number; max: number };

export type TProvider = {
  id: string;
  slug?: string;
  type: TProviderType;
  source: "curated" | "google";
  name: string;
  phone: string;
  dial: string;
  zalo_url: string;
  website: string;
  booking_url: string;
  app_url: string;
  ios_store_url: string;
  android_store_url: string;
  maps_url: string;
  address: string;
  rating: number | null;
  rating_count: number | null;
  delivers_to_hotel: boolean | null;
  deposit: string;
  price_min_vnd: number | null;
  price_max_vnd: number | null;
  price_unit: string;
  note: string;
  verified: boolean;
  verified_at: string | null;
  needs_review: boolean;
};

export type TTransfer = {
  mode: TTransferMode;
  minutes: number;
  price_min_vnd: number;
  price_max_vnd: number;
  price_unit: "per_person" | "per_vehicle";
  note: string;
};

export type TArrivalPoint = {
  id: string;
  code: string;
  kind: "airport" | "bus_station" | "train_station" | "drop_off" | "pier";
  name: string;
  location: { lat: number; lng: number };
  transfers: TTransfer[];
};

export type TDeparture = { time: string; arrive_time: string; day_offset: number };

export type TIntercityOption = {
  id: string;
  slug: string;
  origin: TOrigin;
  mode: TIntercityMode;
  title: string;
  duration_min: number;
  departures_out: TDeparture[];
  departures_back: TDeparture[];
  price_min_vnd: number;
  price_max_vnd: number;
  arrival_point: TArrivalPoint | null;
  pickup: string;
  pros: string[];
  cons: string[];
  providers: TProvider[];
  note: string;
  boarding_lead_min: number;
  verified_at: string | null;
  needs_review: boolean;
};

export type TLocalOption = {
  mode: TLocalMode;
  vehicle: TVehicle;
  seats: number;
  price_unit: "per_km" | "per_day";
  price_min_vnd: number;
  price_max_vnd: number;
  min_fare_vnd: number;
  requirements: string[];
  note: string;
  curated: boolean;
  needs_review: boolean;
};

export type TLocalEstimate = {
  mode: TLocalMode;
  vehicle: TVehicle;
  vehicles: number;
  total: TPriceRange;
  per_person: TPriceRange;
  per_day: TPriceRange | null;
  km_per_day: number;
  rides: number;
  estimated: boolean;
  recommended: boolean;
  reasons: string[];
  warnings: string[];
  requirements: string[];
};

export type TGuide = {
  origin: string;
  origins: TOrigin[];
  intercity: TIntercityOption[];
  arrival_points: TArrivalPoint[];
  local: TLocalOption[];
  ride_apps: TProvider[];
  taxis: TProvider[];
  rentals: TProvider[];
  profile: { warnings: string[]; rainy_months: number[]; walkable_center: boolean; note: string };
  attribution: { provider: string; required: boolean } | null;
};

export type TDestinationGuide = TGuide & { destination: TDestinationRef };

export type TRouteChoice = { route_id: string; depart_time: string };

export type TSaveTransport = {
  outbound: TRouteChoice | null;
  return: TRouteChoice | null;
  arrival_transfer: TTransferMode | "";
  local_mode: TLocalMode | "";
  lang: string;
};

/** Context for the rental message pre-filled with the trip (E3-S3). */
export type TRentalContext = {
  destination: string;
  from?: string;
  to?: string;
  people?: number;
  motorbikes?: number;
  carVehicle?: TVehicle;
};
