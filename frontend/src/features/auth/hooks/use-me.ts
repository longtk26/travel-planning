import { useQuery } from "@tanstack/react-query";
import { fetchMe } from "../api/auth-api";

export const meKey = ["auth", "me"] as const;

/** Who is signed in (null user = signed out). */
export function useMe() {
  const query = useQuery({ queryKey: meKey, queryFn: ({ signal }) => fetchMe(signal), staleTime: 5 * 60 * 1000 });
  return { me: query.data, user: query.data?.user ?? null, isLoading: query.isLoading };
}
