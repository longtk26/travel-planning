// Mirrors backend/app/modules/itinerary/dto/group.dto.go (Epic 5).
import type { TDestinationRef } from "@/features/trips/types";

export type TRole = "owner" | "treasurer" | "member";
export type TCostCategory = "food" | "transport" | "accommodation" | "tickets" | "shopping" | "other";
export const costCategories: TCostCategory[] = ["food", "transport", "accommodation", "tickets", "shopping", "other"];

export type TMember = {
  id: string;
  name: string;
  avatar_url: string;
  role: TRole;
  status: "joined" | "left";
  code: string;
  is_guest: boolean;
  is_me: boolean;
  phone?: string;
  email?: string;
  claim_name?: string;
  joined_at: string;
};

export type TGroupTrip = { id: string; destination: TDestinationRef; start_date: string; days: number; nights: number };

export type TActivity = { actor: string; kind: string; params: Record<string, string>; created_at: string };

export type TGroup = {
  trip: TGroupTrip;
  name: string;
  edit_permission: "owner" | "members";
  max_members: number;
  invite: { code: string; expires_at: string; valid: boolean } | null;
  members: TMember[];
  me_id: string;
  can_manage: boolean;
  activity: TActivity[];
};

export type TInvitePreview = {
  valid: boolean;
  reason?: "expired" | "full";
  group_name: string;
  owner_name: string;
  member_count: number;
  trip: TGroupTrip;
  guests: { id: string; name: string }[];
  already_member: boolean;
  pending_claim: boolean;
};

export type TJoinResult = { trip_id: string; status: "joined" | "pending" };

export type TShare = { member_id: string; amount_vnd: number };

export type TCostNote = {
  id: string;
  day_index: number | null;
  place: { id: string; name: string; available: boolean } | null;
  title: string;
  category: TCostCategory;
  amount_vnd: number;
  paid_by: string | null;
  split_mode: "equal" | "exact";
  spent_on: string;
  note: string;
  created_by: string;
  shares: TShare[];
  can_edit: boolean;
  updated_at: string;
};

export type TMemberBill = {
  member_id: string;
  lines: { note_id: string; amount_vnd: number }[];
  share_vnd: number;
  paid_vnd: number;
  balance_vnd: number;
};

export type TBill = {
  total_vnd: number;
  untracked_vnd: number;
  members: TMemberBill[];
  transfers: { from_member_id: string; to_member_id: string; amount_vnd: number }[];
};

export type TCosts = {
  trip: TGroupTrip;
  members: TMember[];
  me_id: string;
  notes: TCostNote[];
  bill: TBill;
  places: { day_index: number; place_id: string; name: string }[];
  estimate_per_person: { min: number; max: number } | null;
  can_manage: boolean;
};

export type TCostNoteInput = {
  day_index: number | null;
  place_id: string | null;
  title: string;
  category: TCostCategory;
  amount_vnd: number;
  paid_by: string | null;
  split_mode: "equal" | "exact";
  participants: string[];
  shares: TShare[];
  spent_on: string;
  note: string;
  lang: string;
};
