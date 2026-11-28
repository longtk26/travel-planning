import { useEffect, useRef } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ApiError } from "@/lib/api-client";
import { t } from "@/i18n/translate";
import {
  fetchTrip,
  fetchVersions,
  generateItinerary,
  restoreVersion,
  saveItinerary,
  updateTrip,
} from "../api/trips-api";
import { tripKeys } from "../query-keys";
import type { TSaveItinerary, TTripDetail, TUpdateTripInput } from "../types";

type TTripMessages = { saveError: string; conflict: string };

/**
 * Server state of one trip page: the detail query and every write. Each write returns the new detail (with
 * violations and cost), which replaces the cached one; a 409 means someone saved first, so the page reloads.
 */
export function useTrip(tripId: string, lang: string, messages: TTripMessages, autoGenerate: boolean) {
  const queryClient = useQueryClient();
  const key = tripKeys.detail(tripId, lang);

  const detail = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => fetchTrip(tripId, lang, signal),
    retry: (count, error) => !(error instanceof ApiError && error.status === 404) && count < 2,
    // A group trip changes under everyone's eyes (E5-S5): refresh every 10 s.
    refetchInterval: (q) => (q.state.data?.access?.is_group ? 10_000 : false),
  });

  function onSuccess(next: TTripDetail) {
    queryClient.setQueryData(key, next);
    void queryClient.invalidateQueries({ queryKey: tripKeys.versions(tripId) });
    void queryClient.invalidateQueries({ queryKey: tripKeys.mine(lang) });
  }

  function onError(error: Error) {
    if (error instanceof ApiError && error.status === 409) {
      toast.warning(messages.conflict);
      void queryClient.invalidateQueries({ queryKey: key });
      return;
    }
    toast.error(t(messages.saveError, { message: error.message }));
  }

  const generate = useMutation({
    mutationFn: (dayIndex?: number) => generateItinerary(tripId, lang, dayIndex),
    onSuccess,
    onError,
  });
  const save = useMutation({
    mutationFn: (body: Omit<TSaveItinerary, "lang">) => saveItinerary(tripId, { ...body, lang }),
    onSuccess,
    onError,
  });
  const restore = useMutation({
    mutationFn: (version: number) => restoreVersion(tripId, version, lang),
    onSuccess,
    onError,
  });
  const update = useMutation({
    mutationFn: (input: Omit<TUpdateTripInput, "lang">) => updateTrip(tripId, { ...input, lang }),
    onSuccess,
    onError,
  });

  // Coming from the wizard (?generate=1): build the plan once the draft is loaded.
  const started = useRef(false);
  const data = detail.data;
  useEffect(() => {
    if (!autoGenerate || started.current || !data || data.trip.itinerary_version > 0) return;
    started.current = true;
    generate.mutate(undefined);
    window.history.replaceState(null, "", window.location.pathname);
  }, [autoGenerate, data, generate]);

  return {
    detail: data,
    isLoading: detail.isPending,
    notFound: detail.error instanceof ApiError && detail.error.status === 404,
    isError: detail.isError,
    retry: () => detail.refetch(),
    generate,
    save,
    restore,
    update,
    isBusy: generate.isPending || save.isPending || restore.isPending || update.isPending,
  };
}

export function useVersions(tripId: string, enabled: boolean) {
  return useQuery({
    queryKey: tripKeys.versions(tripId),
    queryFn: ({ signal }) => fetchVersions(tripId, signal),
    enabled,
  });
}
