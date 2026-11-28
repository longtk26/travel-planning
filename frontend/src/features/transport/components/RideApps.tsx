"use client";

import { Phone, Smartphone } from "lucide-react";
import { Button } from "@/components/ui/button";
import { t } from "@/i18n/translate";
import { useOpenApp } from "../hooks/use-open-app";
import type { TTransportStrings } from "../strings";
import type { TProvider } from "../types";

/** Ride-hailing apps and taxi brands of the destination (E3-S4). */
export function RideApps({ apps, taxis, strings: s }: { apps: TProvider[]; taxis: TProvider[]; strings: TTransportStrings }) {
  const openApp = useOpenApp();
  return (
    <div className="flex flex-col gap-3">
      {apps.length === 0 && <p className="text-sm text-muted-foreground">{s.noApps}</p>}
      <div className="flex flex-wrap gap-2">
        {apps.map((app) => (
          <Button key={app.id} variant="outline" className="h-10 rounded-lg px-3.5" onClick={() => openApp(app)}>
            <Smartphone data-icon="inline-start" />
            {t(s.openApp, { app: app.name })}
          </Button>
        ))}
        {taxis
          .filter((taxi) => taxi.dial)
          .map((taxi) => (
            <Button key={taxi.id} asChild variant="outline" className="h-10 rounded-lg px-3.5">
              <a href={`tel:${taxi.dial}`}>
                <Phone data-icon="inline-start" />
                {taxi.name}
                <span className="font-mono text-xs tabular-nums text-muted-foreground">{taxi.phone}</span>
              </a>
            </Button>
          ))}
      </div>
    </div>
  );
}
