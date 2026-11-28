import type { TDictionary } from "@/i18n/get-dictionary";

/** The dictionary slice transport components need (passed to client components as plain props). */
export function transportStrings(dict: TDictionary) {
  return { ...dict.transport, units: dict.units, origins: dict.transport.origins };
}

export type TTransportStrings = ReturnType<typeof transportStrings>;
