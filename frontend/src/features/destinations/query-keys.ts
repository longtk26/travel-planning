export const destinationKeys = {
  all: ["destinations"] as const,
  lists: () => [...destinationKeys.all, "list"] as const,
  list: (lang: string, q: string) => [...destinationKeys.lists(), { lang, q }] as const,
};
