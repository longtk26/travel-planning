import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ApiError } from "@/lib/api-client";
import { createCost, deleteCost, fetchCosts, updateCost } from "../api/group-api";
import { groupKeys } from "../query-keys";
import type { TCostNoteInput, TCosts } from "../types";

/** Cost notes and bills (E5-S8/S9), polled so everyone sees new notes within 10 s. */
export function useCosts(tripId: string, lang: string, messages: { saved: string; deleted: string; error: string }) {
  const queryClient = useQueryClient();
  const key = groupKeys.costs(tripId, lang);
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => fetchCosts(tripId, lang, signal),
    refetchInterval: 10_000,
    retry: (count, error) => !(error instanceof ApiError && [401, 403, 404].includes(error.status)) && count < 2,
  });
  const set = (next: TCosts) => queryClient.setQueryData(key, next);
  const save = useMutation({
    mutationFn: ({ id, body }: { id?: string; body: TCostNoteInput }) => (id ? updateCost(tripId, id, body) : createCost(tripId, body)),
    onSuccess: (next) => {
      set(next);
      toast.success(messages.saved);
    },
    onError: (e) => toast.error(e.message || messages.error),
  });
  const remove = useMutation({
    mutationFn: (id: string) => deleteCost(tripId, id, lang),
    onSuccess: (next) => {
      set(next);
      toast.success(messages.deleted);
    },
    onError: (e) => toast.error(e.message || messages.error),
  });
  const error = query.error;
  return {
    costs: query.data,
    isLoading: query.isLoading,
    notGroup: error instanceof ApiError && error.status === 404 && /group/i.test(error.message),
    save,
    remove,
  };
}
