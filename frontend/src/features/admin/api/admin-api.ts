import { apiGet } from "@/lib/api-client";
import type { TActivity, TDays, TGoogleUsage, TOverview, TSystem, TUsers, TUserSort } from "../types";

const get = <TData>(path: string, params: Record<string, string | number>, signal?: AbortSignal) =>
  apiGet<TData>(`/api/v1/admin/${path}?${new URLSearchParams(Object.entries(params).map(([k, v]) => [k, String(v)]))}`, signal);

export const fetchOverview = (signal?: AbortSignal) => get<TOverview>("overview", {}, signal);

export const fetchGoogleUsage = (days: TDays, signal?: AbortSignal) => get<TGoogleUsage>("google", { days }, signal);

export type TUsersQuery = { q: string; sort: TUserSort; days: TDays; page: number };

export const fetchUsers = (query: TUsersQuery, signal?: AbortSignal) => get<TUsers>("users", { ...query }, signal);

export const fetchActivity = (days: TDays, signal?: AbortSignal) => get<TActivity>("activity", { days }, signal);

export const fetchSystem = (days: TDays, signal?: AbortSignal) => get<TSystem>("system", { days }, signal);
