// Mirrors the Go API DTOs (snake_case JSON) in backend/app/modules/itinerary/dto.
import type { TAttribution, TGeoPoint, TPlaceCategory } from "@/features/places/types";
import type { TRoomOption, TStay } from "@/features/stays/types";
import type { TGuide, TIntercityMode, TLocalEstimate, TLocalMode, TProvider, TTransfer, TTransferMode } from "@/features/transport/types";

export type TBudgetLevel = "budget" | "mid" | "premium";
export type TPace = "relaxed" | "balanced" | "packed";
export type TOriginCity = "hcm" | "hanoi" | "other";
export type TInterest = "nature" | "food" | "cafe" | "photo" | "nightlife" | "culture" | "adventure" | "family";
export type TItemType = "activity" | "meal" | "transport" | "accommodation" | "free_time" | "custom";
export type TGenerationSource = "llm" | "template" | "heuristic";

export const interests: TInterest[] = ["nature", "food", "cafe", "photo", "culture", "adventure", "nightlife", "family"];

export type TPriceRange = { min: number; max: number };

/** requested: prepared on a traveller's request with places only (no stays or transport to choose). */
export type TDestinationRef = {
  id: string;
  slug: string;
  slug_en: string;
  name: string;
  requested?: boolean;
  /** Outside Vietnam: no cost estimate. */
  abroad?: boolean;
  country_code?: string;
};

export type TNotice = {
  code: "must_visit_closed" | "must_visit_no_time" | "must_visit_unknown";
  place_id?: string;
  place_name?: string;
};

export type TTrip = {
  id: string;
  destination: TDestinationRef;
  start_date: string;
  end_date: string;
  days: number;
  nights: number;
  origin_city: TOriginCity;
  party_size: number;
  budget_level: TBudgetLevel;
  pace: TPace;
  interests: TInterest[];
  must_visit_place_ids: string[];
  arrive_time: string;
  depart_time: string;
  status: "draft" | "planned" | "ongoing" | "completed";
  itinerary_version: number;
  generated_source: TGenerationSource | null;
  notices: TNotice[];
  transport: TTransportChoice;
  stay: { accommodation_id: string | null; room_option: string; booked: boolean; actual_total_vnd: number | null };
  created_at: string;
  updated_at: string;
};

/** What the caller may do with the trip (Epic 5). */
export type TAccess = {
  role: "owner" | "treasurer" | "member";
  can_edit: boolean;
  can_manage: boolean;
  is_group: boolean;
  member_id?: string;
  group_name?: string;
  member_count: number;
};

/** The trip's transport choice (Epic 3). */
export type TTransportChoice = {
  outbound_route_id: string | null;
  outbound_depart_time: string | null;
  return_route_id: string | null;
  return_depart_time: string | null;
  arrival_transfer: TTransferMode | "";
  local_mode: TLocalMode | "";
  effective_local_mode: TLocalMode;
  arrive_block_min: number;
  depart_block_min: number;
};

/** Arrival / departure item details with the chosen intercity transport. */
export type TItemTransport = {
  mode: TIntercityMode;
  title: string;
  providers: string[];
  depart_time: string;
  arrive_time: string;
  day_offset: number;
  point: { name: string; kind: string } | null;
  transfer: TTransfer | null;
  boarding_lead_min: number;
};

export type TTripTransportInfo = {
  local_mode: TLocalMode;
  local_chosen: boolean;
  local: TLocalEstimate | null;
  ride_apps: TProvider[];
  taxis: TProvider[];
};

export type TTripTransport = {
  trip: TTrip;
  guide: TGuide;
  local: TLocalEstimate[];
  has_plan: boolean;
};

export type TItemPlace = {
  id: string;
  name: string;
  category: TPlaceCategory;
  area?: string;
  google_place_id: string | null;
  rating: number | null;
  rating_count: number | null;
  location: TGeoPoint | null;
  available: boolean;
};

export type TTravelMode = "walk" | "motorbike" | "car";

export type TTravelLeg = {
  mode: TTravelMode;
  distance_m: number;
  minutes: number;
  cost_min_vnd: number;
  cost_max_vnd: number;
};

export type TCostCategory = "transport_intercity" | "transport_local" | "accommodation" | "food" | "tickets" | "other";

export type TItemCost = { per_person: TPriceRange; total: TPriceRange; category: TCostCategory; exact: boolean };

export type TItineraryItem = {
  id: string;
  type: TItemType;
  kind?: string;
  start_min: number;
  end_min: number;
  title: string;
  note: string;
  note_vi: string;
  note_en: string;
  locked: boolean;
  place: TItemPlace | null;
  location: TGeoPoint | null;
  cost_min_vnd: number | null;
  cost_max_vnd: number | null;
  cost: TItemCost;
  travel_to_next: TTravelLeg | null;
  navigate_url?: string;
  transport: TItemTransport | null;
  stay: { id: string; name: string; type: string; area: { code: string; name: string } | null } | null;
};

export type TItineraryDay = {
  index: number;
  date: string;
  weekday: number;
  start_min: number;
  end_min: number;
  items: TItineraryItem[];
};

export type TViolation = {
  code: string;
  severity: "error" | "warning";
  day_index: number;
  item_id?: string;
  kind?: string;
  params?: Record<string, number>;
};

export type TCostLine = { category: TCostCategory; total: TPriceRange; per_person: TPriceRange; included: boolean };

export type TCostBreakdown = {
  lines: TCostLine[];
  total: TPriceRange;
  per_person: TPriceRange;
  party_size: number;
  rooms: number;
  nights: number;
  notes: string[];
};

export type TTripDetail = {
  trip: TTrip;
  days: TItineraryDay[];
  violations: TViolation[];
  /** null outside Vietnam (our prices are Vietnamese). */
  cost: TCostBreakdown | null;
  attribution: TAttribution | null;
  constraints: {
    meals: { kind: string; start_min: number; end_min: number }[];
    check_in_min: number;
    check_out_min: number;
    buffer_min: number;
  };
  transport: TTripTransportInfo;
  access: TAccess;
  stay: {
    available: boolean;
    selected: TStay | null;
    option: TRoomOption | null;
    booked: boolean;
    actual_total_vnd: number | null;
    top: TStay[];
  };
};

export type TTripCard = {
  id: string;
  destination: TDestinationRef;
  start_date: string;
  days: number;
  nights: number;
  party_size: number;
  status: TTrip["status"];
  updated_at: string;
  role: "owner" | "member";
  is_group: boolean;
  member_count: number;
};

export type TVersion = {
  version: number;
  reason: "generate" | "regenerate_day" | "edit" | "restore";
  source: TGenerationSource | null;
  item_count: number;
  current: boolean;
  created_at: string;
};

export type TPlaceSuggestion = {
  id: string;
  name: string;
  category: TPlaceCategory;
  area?: string;
  rating: number | null;
  rating_count: number | null;
  distance_m: number | null;
  note: string;
};

// Request bodies.

export type TCreateTripInput = {
  destination: string;
  start_date: string;
  days: number;
  nights?: number;
  custom_duration: boolean;
  origin_city: TOriginCity;
  party_size: number;
  budget_level: TBudgetLevel;
  pace: TPace;
  interests: TInterest[];
  must_visit_place_ids: string[];
  arrive_time?: string;
  depart_time?: string;
  lang: string;
};

export type TUpdateTripInput = Partial<
  Pick<TCreateTripInput, "start_date" | "origin_city" | "party_size" | "budget_level" | "pace" | "interests" | "arrive_time" | "depart_time">
> & { lang: string };

export type TSaveItem = {
  id?: string;
  type: TItemType;
  kind?: string;
  start_min: number;
  end_min: number;
  place_id?: string | null;
  title?: string;
  note_vi?: string;
  note_en?: string;
  lat?: number | null;
  lng?: number | null;
  cost_min_vnd?: number | null;
  cost_max_vnd?: number | null;
  locked: boolean;
};

export type TSaveItinerary = {
  base_version: number;
  days: { items: TSaveItem[] }[];
  reflow_days?: number[];
  lang: string;
};
