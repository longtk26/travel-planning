import type { TDictionary } from "@/i18n/get-dictionary";

/** The dictionary slice stay components need (passed to client components as plain props). */
export function stayStrings(dict: TDictionary) {
  return { ...dict.stay, budgets: dict.plan.budgets, actions: dict.transport.actions };
}

export type TStayStrings = ReturnType<typeof stayStrings>;
