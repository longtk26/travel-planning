export const stayKeys = {
  all: ["stays"] as const,
  trip: (tripId: string, lang: string, type: string, area: string) => [...stayKeys.all, "trip", tripId, lang, type, area] as const,
};
