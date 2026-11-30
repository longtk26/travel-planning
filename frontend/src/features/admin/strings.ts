import type { TDictionary } from "@/i18n/get-dictionary";
import type { TLocale } from "@/i18n/config";

export type TAdminStrings = TDictionary["admin"];

export type TAdminProps = { lang: TLocale; strings: TAdminStrings };
