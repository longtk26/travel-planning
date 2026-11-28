// Mirrors the Go API views in backend/app/modules/accommodation/ports/in (Epic 4).
import type { TDestinationRef, TTrip } from "@/features/trips/types";

export type TStayType = "hotel" | "homestay" | "villa" | "hostel" | "resort" | "glamping";
export type TUnitKind = "double" | "family" | "dorm_bed" | "private" | "whole";
export type TRoomOptionCode = "doubles" | "families" | "mixed" | "dorm" | "privates" | "whole";
export type TBookingChannel = "agoda" | "booking" | "traveloka";

export const stayTypes: TStayType[] = ["hotel", "homestay", "villa", "resort", "hostel", "glamping"];

export type TPriceRange = { min: number; max: number };

export type TArea = {
  code: string;
  name: string;
  description: string;
  center: { lat: number; lng: number };
  radius_km: number;
  pros: string[];
  cons: string[];
  types: TStayType[];
  price: TPriceRange;
  km_per_day: number | null;
  rank: number;
  recommended: boolean;
  stay_count: number;
};

export type TRoomOption = {
  code: TRoomOptionCode;
  parts: { kind: TUnitKind; units: number; price: TPriceRange }[];
  units: number;
  per_night: TPriceRange;
  total: TPriceRange;
  per_person: TPriceRange;
  recommended: boolean;
};

export type TStay = {
  id: string;
  type: TStayType;
  source: "curated" | "google";
  name: string;
  area: { code: string; name: string } | null;
  rating: number | null;
  rating_count: number | null;
  address: string;
  maps_url: string;
  phone: string;
  dial: string;
  zalo_url: string;
  website: string;
  price_per_night: TPriceRange;
  unit_kind: TUnitKind;
  price_estimated: boolean;
  price_tier: string;
  room_options: TRoomOption[];
  check_in: string;
  check_out: string;
  amenities: string[];
  booking: { channel: TBookingChannel; url: string }[];
  recommended: boolean;
  reasons: string[];
};

export type TRecommendation = {
  areas: TArea[];
  stays: TStay[];
  total: number;
  nights: number;
  party_size: number;
  budget: string;
  attribution: { provider: string; required: boolean } | null;
};

export type TDestinationStays = TRecommendation & { destination: TDestinationRef };

export type TTripStay = {
  trip: TTrip;
  recommendation: TRecommendation;
  selected: TStay | null;
  has_plan: boolean;
  overfull_days: number[];
};

export type TSaveStay = {
  accommodation_id: string | null;
  room_option: TRoomOptionCode | "";
  booked: boolean;
  actual_total_vnd: number | null;
  lang: string;
};

/** Context for the direct booking request (E4-S4). */
export type TStayMessageContext = { from?: string; to?: string; people: number };
