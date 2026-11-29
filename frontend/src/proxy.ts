import { NextResponse, type NextRequest } from "next/server";
import {
  costsSegment,
  creditsSegment,
  groupSegment,
  joinSegment,
  placesSegment,
  planSegment,
  staySegment,
  transportSegment,
  tripsSegment,
} from "@/i18n/config";

/**
 * Locale routing:
 * - `/en/...` is served as-is from `app/[lang]` with lang = en.
 * - Unprefixed paths are Vietnamese: rewritten to `/vi/...`, mapping the localized segments to their folders
 *   (`dia-diem` → `places`, `len-ke-hoach` → `plan`, `chuyen-di` → `trips`, `di-chuyen` → `transport`, `cho-o` → `stay`, `nhom` → `group`, `chi-phi` → `costs`, `tham-gia` → `join`, `nguon-anh` → `credits`, under a
 *   destination or a trip).
 * - `/vi/...` redirects to the unprefixed canonical URL.
 */
export function proxy(request: NextRequest) {
  const segments = request.nextUrl.pathname.split("/").filter(Boolean);
  const url = request.nextUrl.clone();

  if (segments[0] === "vi") {
    url.pathname = `/${segments.slice(1).join("/")}`;
    return NextResponse.redirect(url, 308);
  }
  if (segments[0] === "en") {
    return NextResponse.next();
  }

  if (segments[0] === tripsSegment.vi) {
    segments[0] = "trips";
    if (segments[2] === transportSegment.vi) segments[2] = "transport";
    if (segments[2] === staySegment.vi) segments[2] = "stay";
    if (segments[2] === groupSegment.vi) segments[2] = "group";
    if (segments[2] === costsSegment.vi) segments[2] = "costs";
  }
  if (segments[0] === joinSegment.vi) segments[0] = "join";
  if (segments[0] === creditsSegment.vi) segments[0] = "credits";
  if (segments[1] === placesSegment.vi) segments[1] = "places";
  if (segments[1] === transportSegment.vi) segments[1] = "transport";
  if (segments[1] === staySegment.vi) segments[1] = "stay";
  if (segments[1] === planSegment.vi) segments[1] = "plan";
  url.pathname = segments.length ? `/vi/${segments.join("/")}` : "/vi";
  return NextResponse.rewrite(url);
}

export const config = {
  // Skip the API rewrite, Next internals and files with an extension (favicon, images, robots.txt).
  matcher: ["/((?!api|_next|.*\\..*).*)"],
};
