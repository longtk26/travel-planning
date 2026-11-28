import { useCallback } from "react";
import type { TProvider } from "../types";

const fallbackDelayMs = 1500;

function platform(): "ios" | "android" | "desktop" {
  if (typeof navigator === "undefined") return "desktop";
  const ua = navigator.userAgent;
  if (/iPhone|iPad|iPod/i.test(ua)) return "ios";
  if (/Android/i.test(ua)) return "android";
  return "desktop";
}

/**
 * Opens a ride-hailing app (E3-S4). On a phone the app's deep link is tried first; if the page is still visible
 * after a moment the app is probably not installed, so the store page (or the website) opens instead. Desktops
 * go straight to the website. Only the stop's name is passed to the app, never Google coordinates.
 */
export function useOpenApp() {
  return useCallback((app: TProvider, dropOff?: string) => {
    const os = platform();
    const store = (os === "ios" ? app.ios_store_url : os === "android" ? app.android_store_url : "") || app.website;
    if (os === "desktop" || !app.app_url) {
      if (store) window.open(store, "_blank", "noopener,noreferrer");
      return;
    }
    const link = app.app_url.replace("{name}", encodeURIComponent(dropOff ?? ""));
    const timer = window.setTimeout(() => {
      if (document.visibilityState === "visible" && store) window.location.href = store;
    }, fallbackDelayMs);
    document.addEventListener("visibilitychange", () => window.clearTimeout(timer), { once: true });
    window.location.href = link;
  }, []);
}
