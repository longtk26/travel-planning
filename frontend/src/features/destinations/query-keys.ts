export const destinationKeys = {
  mine: ["destinations", "mine"] as const,
  mineOf: (userId: string, lang: string) => [...destinationKeys.mine, userId, lang] as const,
};
