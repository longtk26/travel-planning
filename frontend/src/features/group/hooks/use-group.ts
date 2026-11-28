import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { tripKeys } from "@/features/trips/query-keys";
import { ApiError } from "@/lib/api-client";
import * as api from "../api/group-api";
import { groupKeys } from "../query-keys";
import type { TGroup } from "../types";

/** The group page: the group (polled while open, E5-S5) and every management action. */
export function useGroup(tripId: string, lang: string, messages: { saved: string; error: string }) {
  const queryClient = useQueryClient();
  const key = groupKeys.group(tripId, lang);
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => api.fetchGroup(tripId, lang, signal),
    refetchInterval: 10_000,
    retry: (count, error) => !(error instanceof ApiError && [401, 403, 404].includes(error.status)) && count < 2,
  });

  function done(next: TGroup) {
    queryClient.setQueryData(key, next);
    void queryClient.invalidateQueries({ queryKey: tripKeys.all });
  }

  const mutation = useMutation({
    mutationFn: (run: () => Promise<TGroup>) => run(),
    onSuccess: done,
  });

  function act(run: () => Promise<TGroup>, opts?: { quiet?: boolean; onError?: (e: Error) => boolean }) {
    mutation.mutate(run, {
      onSuccess: () => !opts?.quiet && toast.success(messages.saved),
      onError: (e) => {
        if (opts?.onError?.(e)) return;
        toast.error(e.message || messages.error);
      },
    });
  }

  const create = useMutation({
    mutationFn: (name: string) => api.createGroup(tripId, name, lang),
    onSuccess: done,
    onError: (e) => toast.error(e.message || messages.error),
  });

  const error = query.error;
  return {
    group: query.data,
    isLoading: query.isLoading,
    /** 404 "not a group trip" or no access; 401 signed out. */
    status: error instanceof ApiError ? error.status : 0,
    notGroup: error instanceof ApiError && error.status === 404 && /group/i.test(error.message),
    retry: () => void query.refetch(),
    busy: mutation.isPending || create.isPending,
    create,
    act,
    api,
  };
}
