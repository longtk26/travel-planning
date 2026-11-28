import type { TDictionary } from "@/i18n/get-dictionary";

/** The dictionary slices group pages need (passed to client components as plain props). */
export function groupStrings(dict: TDictionary) {
  return {
    ...dict.group,
    auth: dict.auth,
    people: dict.trip.people,
    notFound: dict.trip.notFound,
    notFoundHint: dict.trip.notFoundHint,
    workspace: dict.trip.workspace,
  };
}

export function costStrings(dict: TDictionary) {
  return {
    ...dict.costs,
    group: dict.group,
    auth: dict.auth,
    notFound: dict.trip.notFound,
    notFoundHint: dict.trip.notFoundHint,
    workspace: dict.trip.workspace,
  };
}

export function joinStrings(dict: TDictionary) {
  return { ...dict.join, auth: dict.auth };
}

export type TGroupStrings = ReturnType<typeof groupStrings>;
export type TCostStrings = ReturnType<typeof costStrings>;
export type TJoinStrings = ReturnType<typeof joinStrings>;
