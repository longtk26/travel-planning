import { useMemo, useState } from "react";
import type { TTripTransport } from "@/features/trips/types";
import type { TLocalMode, TRouteChoice, TSaveTransport, TTransferMode } from "../types";

type TDraft = {
  outbound: TRouteChoice | null;
  return: TRouteChoice | null;
  arrival_transfer: TTransferMode | "";
  local_mode: TLocalMode | "";
};

function fromTrip(data: TTripTransport): TDraft {
  const c = data.trip.transport;
  return {
    outbound: c.outbound_route_id && c.outbound_depart_time ? { route_id: c.outbound_route_id, depart_time: c.outbound_depart_time } : null,
    return: c.return_route_id && c.return_depart_time ? { route_id: c.return_route_id, depart_time: c.return_depart_time } : null,
    arrival_transfer: c.arrival_transfer,
    local_mode: c.local_mode,
  };
}

/**
 * The unsaved transport choice. It starts from the saved one; the page remounts the form after a save, so the
 * new saved choice becomes the baseline again.
 */
export function useTransportDraft(data: TTripTransport) {
  const initial = useMemo(() => fromTrip(data), [data]);
  const [draft, setDraft] = useState<TDraft>(initial);

  function setRoute(direction: "outbound" | "return", routeId: string, time: string | null) {
    setDraft((d) => {
      const next = { ...d, [direction]: time ? { route_id: routeId, depart_time: time } : null };
      if (direction === "outbound" && next.outbound?.route_id !== d.outbound?.route_id) {
        // Another arrival point: its default transfer applies until the traveller picks one.
        next.arrival_transfer = "";
      }
      return next;
    });
  }

  const dirty = JSON.stringify(draft) !== JSON.stringify(initial);

  function body(lang: string): TSaveTransport {
    return { ...draft, lang };
  }

  return {
    draft,
    dirty,
    body,
    setOutbound: (routeId: string, time: string | null) => setRoute("outbound", routeId, time),
    setReturn: (routeId: string, time: string | null) => setRoute("return", routeId, time),
    setTransfer: (mode: TTransferMode) => setDraft((d) => ({ ...d, arrival_transfer: mode })),
    setLocal: (mode: TLocalMode) => setDraft((d) => ({ ...d, local_mode: d.local_mode === mode ? "" : mode })),
    reset: () => setDraft(initial),
  };
}
