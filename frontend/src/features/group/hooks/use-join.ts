import { useState } from "react";
import { useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { ApiError } from "@/lib/api-client";
import { fetchInvite, joinInvite } from "../api/group-api";
import { groupKeys } from "../query-keys";

/** The invite page (E5-S2): preview, then join or claim a guest name. */
export function useJoin(code: string, lang: TLocale) {
  const queryClient = useQueryClient();
  const router = useRouter();
  const [claim, setClaim] = useState<string>("");
  const key = groupKeys.invite(code, lang);
  const preview = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => fetchInvite(code, lang, signal),
    retry: (count, error) => !(error instanceof ApiError && error.status === 404) && count < 2,
  });
  const join = useMutation({
    mutationFn: () => joinInvite(code, claim || null),
    onSuccess: (res) => {
      void queryClient.invalidateQueries({ queryKey: ["trips"] });
      if (res.status === "joined") router.push(routes.trip(lang, res.trip_id));
      else void preview.refetch();
    },
    onError: (e) => toast.error(e.message),
  });
  return {
    preview: preview.data,
    isLoading: preview.isLoading,
    invalid: preview.error instanceof ApiError && preview.error.status === 404,
    claim,
    setClaim,
    join,
  };
}
