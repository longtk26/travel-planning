/** Fills `{name}` placeholders in a dictionary string. */
export function t(template: string, values: Record<string, string | number> = {}): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) =>
    key in values ? String(values[key]) : match,
  );
}

/** Label for a tag from the dictionary, or a readable fallback for tags without a translation. */
export function tagLabel(tags: Record<string, string>, tag: string): string {
  return tags[tag] ?? tag.replace(/-/g, " ").replace(/^\w/, (c) => c.toUpperCase());
}
