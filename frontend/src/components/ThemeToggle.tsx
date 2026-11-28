"use client";

import { useSyncExternalStore } from "react";
import { Monitor, Moon, Sun } from "lucide-react";
import { cn } from "@/lib/utils";

type TThemeMode = "system" | "light" | "dark";

const STORAGE_KEY = "didau-theme";
const listeners = new Set<() => void>();

function readTheme(): TThemeMode {
  try {
    const saved = window.localStorage.getItem(STORAGE_KEY);
    if (saved === "light" || saved === "dark") return saved;
  } catch {
    // Ignore storage access errors in private browsing contexts.
  }
  return "system";
}

function getServerSnapshot(): TThemeMode {
  return "system";
}

function subscribe(callback: () => void) {
  listeners.add(callback);
  const onStorage = (event: StorageEvent) => {
    if (event.key === STORAGE_KEY) callback();
  };
  window.addEventListener("storage", onStorage);
  return () => {
    listeners.delete(callback);
    window.removeEventListener("storage", onStorage);
  };
}

function writeTheme(next: TThemeMode) {
  const root = document.documentElement;
  if (next === "system") {
    root.removeAttribute("data-theme");
  } else {
    root.setAttribute("data-theme", next);
  }
  try {
    if (next === "system") {
      window.localStorage.removeItem(STORAGE_KEY);
    } else {
      window.localStorage.setItem(STORAGE_KEY, next);
    }
  } catch {
    // Ignore storage access errors.
  }
  listeners.forEach((listener) => listener());
}

type ThemeToggleProps = {
  labels: {
    label: string;
    system: string;
    light: string;
    dark: string;
  };
  className?: string;
};

export function ThemeToggle({ labels, className }: ThemeToggleProps) {
  const mode = useSyncExternalStore(subscribe, readTheme, getServerSnapshot);

  const options: { value: TThemeMode; label: string; icon: typeof Sun }[] = [
    { value: "light", label: labels.light, icon: Sun },
    { value: "dark", label: labels.dark, icon: Moon },
    { value: "system", label: labels.system, icon: Monitor },
  ];

  return (
    <div
      role="group"
      aria-label={labels.label}
      className={cn(
        "inline-flex items-center rounded-lg border border-border bg-card/80 p-0.5 text-muted-foreground",
        className,
      )}
    >
      {options.map(({ value, label, icon: Icon }) => {
        const active = mode === value;
        return (
          <button
            key={value}
            type="button"
            aria-pressed={active}
            title={label}
            aria-label={label}
            onClick={() => writeTheme(value)}
            className={cn(
              "inline-flex size-7 items-center justify-center rounded-md transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
              active ? "bg-muted text-foreground shadow-2xs" : "hover:text-foreground",
            )}
          >
            <Icon className="size-3.5" aria-hidden />
          </button>
        );
      })}
    </div>
  );
}
