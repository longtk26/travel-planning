export const tripKeys = {
  all: ["trips"] as const,
  mine: (lang: string) => [...tripKeys.all, "mine", lang] as const,
  detail: (tripId: string, lang: string) => [...tripKeys.all, "detail", tripId, lang] as const,
  versions: (tripId: string) => [...tripKeys.all, "versions", tripId] as const,
  alternatives: (tripId: string, itemId: string, lang: string) =>
    [...tripKeys.all, "alternatives", tripId, itemId, lang] as const,
};
