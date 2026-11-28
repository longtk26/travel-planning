import "server-only";
import type { TLocale } from "./config";
import type vi from "./dictionaries/vi.json";

export type TDictionary = typeof vi;

const dictionaries: Record<TLocale, () => Promise<TDictionary>> = {
  vi: () => import("./dictionaries/vi.json").then((module) => module.default),
  en: () => import("./dictionaries/en.json").then((module) => module.default),
};

export function getDictionary(lang: TLocale): Promise<TDictionary> {
  return dictionaries[lang]();
}
