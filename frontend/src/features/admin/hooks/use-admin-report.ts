import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { ApiError } from "@/lib/api-client";
import { adminKeys } from "../query-keys";

const REFRESH_MS = 60_000;

/** An admin report: refreshed every minute; while a filter changes, the previous numbers stay on screen. */
export function useAdminReport<TData>(name: string, params: Record<string, unknown>, fetcher: (signal: AbortSignal) => Promise<TData>) {
  return useQuery({
    queryKey: adminKeys.report(name, params),
    queryFn: ({ signal }) => fetcher(signal),
    placeholderData: keepPreviousData,
    refetchInterval: REFRESH_MS,
    retry: (count, error) => !(error instanceof ApiError && [401, 403].includes(error.status)) && count < 2,
  });
}
