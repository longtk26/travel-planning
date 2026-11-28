export const transportKeys = {
  all: ["transport"] as const,
  trip: (tripId: string, lang: string) => [...transportKeys.all, "trip", tripId, lang] as const,
};
