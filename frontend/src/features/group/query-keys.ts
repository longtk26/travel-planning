export const groupKeys = {
  all: ["group"] as const,
  group: (tripId: string, lang: string) => [...groupKeys.all, "group", tripId, lang] as const,
  costs: (tripId: string, lang: string) => [...groupKeys.all, "costs", tripId, lang] as const,
  invite: (code: string, lang: string) => [...groupKeys.all, "invite", code, lang] as const,
};
