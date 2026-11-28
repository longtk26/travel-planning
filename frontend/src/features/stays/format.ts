import { t } from "@/i18n/translate";
import type { TStayStrings } from "./strings";
import type { TRoomOption, TStayMessageContext } from "./types";

/** "2 double rooms + 1 family room". */
export function roomOptionLabel(o: TRoomOption, s: TStayStrings): string {
  return o.parts.map((p) => t(s.units[p.kind], { count: p.units })).join(" + ");
}

function shortDate(iso: string): string {
  const [, m, d] = iso.split("-");
  return `${d}/${m}`;
}

/** Pre-filled direct booking request (E4-S4) with dates and guests. */
export function stayMessage(s: TStayStrings, option: TRoomOption | undefined, ctx: TStayMessageContext): string {
  const rooms = option ? roomOptionLabel(option, s) : t(s.units.double, { count: Math.ceil(ctx.people / 2) });
  if (ctx.from && ctx.to) {
    return t(s.message, { rooms, people: ctx.people, from: shortDate(ctx.from), to: shortDate(ctx.to) });
  }
  return t(s.messageGeneric, { rooms, people: ctx.people });
}
