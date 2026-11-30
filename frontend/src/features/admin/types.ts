// Mirrors backend/app/modules/admin/dto (E8-S9).
export type TDays = 7 | 30 | 90;

export type TAlertCode =
  | "google_disabled"
  | "google_monthly_limit"
  | "google_no_cap"
  | "google_near_limit"
  | "google_daily_limit"
  | "google_near_daily_limit"
  | "google_own_limit"
  | "google_failures"
  | "server_errors"
  | "queue_stuck"
  | "requests_failed"
  | "request_cap"
  | "request_cap_near"
  | "expired_snapshots"
  | "stale_destinations"
  | "needs_review";

export type TAlert = { level: "critical" | "warning"; code: TAlertCode; params: Record<string, string | number> };

export type TUserStats = {
  total: number;
  new_7d: number;
  new_30d: number;
  active_today: number;
  active_7d: number;
  active_30d: number;
};

export type TGoogleSku = {
  sku: string;
  month_calls: number;
  monthly_cap: number;
  remaining: number | null;
  today_calls: number;
  month_refused: number;
  today_refused: number;
  blocked_by: "monthly" | "daily" | "";
};

export type TGoogleReport = {
  billing_month: string;
  billing_day: string;
  day_resets_at: string;
  month_resets_at: string;
  enabled: boolean;
  skus: TGoogleSku[];
  daily_budgets: { family: string; calls: number; budget: number }[];
};

export type TQueue = {
  queued: number;
  running: number;
  ready: number;
  failed: number;
  oldest_queued_at: string | null;
  this_month: number;
  monthly_cap: number;
};

export type TOverview = {
  alerts: TAlert[];
  users: TUserStats;
  google: TGoogleReport;
  trips_7d: number;
  requests_24h: number;
  server_errors_24h: number;
  queue: TQueue;
  checked_at: string;
};

export type TGoogleUsage = {
  report: TGoogleReport;
  history: { day: string; sku: string; calls: number; refused: number }[];
  purposes: { purpose: string; sku: string; calls: number; failed: number; avg_ms: number }[];
  failures: { sku: string; purpose: string; outcome: string; error_code: string; count: number; last_at: string }[];
  users: { id: string; name: string; email: string; calls: number }[];
};

export type TDayCount = { day: string; count: number };

export type TUserSort = "last_seen" | "created" | "trips" | "google";

export type TUserRow = {
  id: string;
  name: string;
  email: string;
  avatar_url: string;
  created_at: string;
  last_seen_at: string | null;
  sessions: number;
  trips: number;
  groups: number;
  requested: number;
  google_calls: number;
  is_admin: boolean;
};

export type TUsers = {
  stats: TUserStats;
  new_by_day: TDayCount[];
  active_by_day: TDayCount[];
  items: TUserRow[];
  total: number;
  page: number;
  page_size: number;
};

export type TActivity = {
  trips: { created: number; anonymous: number; groups: number; cost_notes: number; payments: number };
  trips_by_day: TDayCount[];
  generations: {
    source: string;
    attempts: number;
    accepted: number;
    avg_ms: number;
    input_tokens: number;
    output_tokens: number;
    cost_usd: number;
  }[];
  destinations: { name: string; requested: boolean; trips: number }[];
  clicks: { name: string; count: number }[];
  queue: TQueue;
};

export type TSystem = {
  traffic: { day: string; requests: number; client_errors: number; server_errors: number }[];
  routes: {
    method: string;
    route: string;
    requests: number;
    client_errors: number;
    server_errors: number;
    avg_ms: number;
    max_ms: number;
  }[];
  data: {
    curated: number;
    stale_curated: number;
    places: number;
    places_with_google: number;
    expired_snapshots: number;
    needs_review: number;
    database_bytes: number;
  };
  queue: TQueue;
  started_at: string;
};
