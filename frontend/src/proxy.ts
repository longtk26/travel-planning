import { NextResponse, type NextRequest } from "next/server";
import { placesSegment } from "@/i18n/config";

/**
 * Locale routing:
 * - `/en/...` is served as-is from `app/[lang]` with lang = en.
 * - Unprefixed paths are Vietnamese: rewritten to `/vi/...`, mapping `dia-diem` to the `places` folder.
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

  if (segments[1] === placesSegment.vi) segments[1] = "places";
  url.pathname = segments.length ? `/vi/${segments.join("/")}` : "/vi";
  return NextResponse.rewrite(url);
}

export const config = {
  // Skip the API rewrite, Next internals and files with an extension (favicon, images, robots.txt).
  matcher: ["/((?!api|_next|.*\\..*).*)"],
};
