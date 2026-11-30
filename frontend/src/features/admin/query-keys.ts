export const adminKeys = {
  all: ["admin"] as const,
  report: (name: string, params: Record<string, unknown>) => [...adminKeys.all, name, params] as const,
};
