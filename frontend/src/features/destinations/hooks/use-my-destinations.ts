import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMe } from "@/features/auth/hooks/use-me";
import { fetchMyDestinations, forgetMyDestination, openMyDestination } from "../api/destinations-api";
import { destinationKeys } from "../query-keys";
import type { TMyDestinations } from "../types";

const POLL_MS = 5000;

/** The signed-in traveller's requested destinations; polls while one of them is being prepared. */
export function useMyDestinations(lang: string) {
  const queryClient = useQueryClient();
  const { user } = useMe();
  const key = destinationKeys.mineOf(user?.id ?? "", lang);
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => fetchMyDestinations(lang, signal),
    enabled: user !== null,
    retry: false,
    refetchInterval: (q) =>
      q.state.status !== "error" && q.state.data?.items.some((d) => d.prep_state === "queued" || d.prep_state === "running") ? POLL_MS : false,
  });

  const refresh = () => queryClient.invalidateQueries({ queryKey: destinationKeys.mine });
  // One after the other: an undo pressed while the removal is under way must be applied after it.
  const scope = { id: "my-destinations" };
  const forget = useMutation({
    scope,
    mutationFn: forgetMyDestination,
    onMutate: async (slug) => {
      await queryClient.cancelQueries({ queryKey: destinationKeys.mine });
      queryClient.setQueryData<TMyDestinations>(key, (old) => old && { items: old.items.filter((d) => d.slug !== slug) });
    },
    onSettled: refresh,
  });
  const restore = useMutation({ scope, mutationFn: openMyDestination, onSettled: refresh });

  return { items: user ? (query.data?.items ?? []) : [], forget, restore };
}
