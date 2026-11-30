"use client";

import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useMe } from "@/features/auth/hooks/use-me";
import { openMyDestination } from "../api/destinations-api";
import { destinationKeys } from "../query-keys";

/**
 * On the pages of a requested destination: puts it on the signed-in traveller's list ("Điểm đến của bạn" on the
 * homepage). Renders nothing; a failure only means it is not remembered this time.
 */
export function RememberDestination({ slug }: { slug: string }) {
  const queryClient = useQueryClient();
  const { user } = useMe();
  const userId = user?.id;

  useEffect(() => {
    if (!userId) return;
    openMyDestination(slug)
      .then(() => queryClient.invalidateQueries({ queryKey: destinationKeys.mine }))
      .catch(() => {});
  }, [userId, slug, queryClient]);

  return null;
}
