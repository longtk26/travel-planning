import { cn } from "@/lib/utils";
import { getDestinationArt, posterToneClass, type TDestinationMotif } from "../art";

type DestinationVisualProps = {
  name: string;
  slug?: string;
  imageUrl: string;
  className?: string;
  priority?: boolean;
  compact?: boolean;
};

/**
 * Destination photograph (self-hosted, from Wikimedia Commons; credited on the photo-credits page) when a hero image is set, or a
 * bespoke field-guide topographic poster derived from the destination's region and landscape motif.
 */
export function DestinationVisual({
  name,
  slug = "",
  imageUrl,
  className,
  priority = false,
  compact = false,
}: DestinationVisualProps) {
  if (imageUrl) {
    return (
      <div className={cn("relative overflow-hidden rounded-xl bg-muted", className)}>
        {/* Self-hosted photos in /public; plain <img> keeps them out of the optimiser's cache sizing for now. */}
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src={imageUrl}
          alt={name}
          loading={priority ? "eager" : "lazy"}
          fetchPriority={priority ? "high" : "auto"}
          decoding="async"
          className="absolute inset-0 size-full object-cover"
        />
      </div>
    );
  }

  const art = getDestinationArt(slug || name.toLowerCase());

  return (
    <div
      role="img"
      aria-label={name}
      className={cn(
        "relative flex size-full flex-col justify-between overflow-hidden rounded-xl text-surface-foreground select-none",
        posterToneClass[art.tone],
        compact ? "p-4" : "p-6",
        className,
      )}
    >
      {/* Layered topographic / landscape illustration */}
      <MotifArtwork motif={art.motif} />

      {/* Subtle inner stamp frame */}
      <div
        aria-hidden
        className="pointer-events-none absolute inset-2.5 rounded-lg border border-surface-foreground/15"
      />

      {/* Coordinate stamp */}
      <div className="relative z-10 flex items-center justify-between gap-2">
        <span className="font-mono text-[0.65rem] tracking-[0.14em] uppercase text-surface-foreground/75">
          {art.coords}
        </span>
        <span
          aria-hidden
          className="inline-block size-1.5 rounded-full bg-surface-foreground/60"
        />
      </div>

      {/* Display serif title watermark */}
      <span
        className={cn(
          "relative z-10 font-display leading-[0.95] font-semibold tracking-tight text-surface-foreground/95",
          compact ? "text-2xl sm:text-3xl" : "text-4xl sm:text-5xl",
        )}
      >
        {name}
      </span>
    </div>
  );
}

function MotifArtwork({ motif }: { motif: TDestinationMotif }) {
  switch (motif) {
    case "karst":
      return (
        <svg
          aria-hidden
          viewBox="0 0 400 260"
          preserveAspectRatio="xMidYMid slice"
          className="pointer-events-none absolute inset-0 size-full text-surface-foreground"
        >
          <circle cx="318" cy="64" r="34" fill="currentColor" fillOpacity="0.12" />
          <path
            d="M0 195 Q42 120 78 168 T152 135 T230 170 T310 122 T400 180 L400 260 L0 260 Z"
            fill="currentColor"
            fillOpacity="0.1"
          />
          <path
            d="M-10 218 Q65 152 120 198 T242 162 T348 192 T420 172 L420 260 L-10 260 Z"
            fill="currentColor"
            fillOpacity="0.14"
          />
          <path
            d="M24 226 Q100 216 180 226 T360 222"
            stroke="currentColor"
            strokeOpacity="0.22"
            strokeWidth="1.5"
            fill="none"
          />
          <path
            d="M44 240 Q130 232 220 240 T380 236"
            stroke="currentColor"
            strokeOpacity="0.16"
            strokeWidth="1.2"
            fill="none"
          />
        </svg>
      );
    case "highland":
      return (
        <svg
          aria-hidden
          viewBox="0 0 400 260"
          preserveAspectRatio="xMidYMid slice"
          className="pointer-events-none absolute inset-0 size-full text-surface-foreground"
        >
          <circle cx="308" cy="68" r="28" fill="currentColor" fillOpacity="0.14" />
          <path
            d="M-10 155 C60 112 135 128 210 98 C280 72 340 105 410 88"
            stroke="currentColor"
            strokeOpacity="0.18"
            strokeWidth="1.25"
            fill="none"
          />
          <path
            d="M-10 180 C70 138 145 152 220 124 C295 96 345 128 410 112"
            stroke="currentColor"
            strokeOpacity="0.22"
            strokeWidth="1.25"
            fill="none"
          />
          <path
            d="M-10 205 C85 162 160 176 235 148 C305 122 355 150 410 138 L410 260 L-10 260 Z"
            fill="currentColor"
            fillOpacity="0.12"
          />
          <path
            d="M-10 232 C95 194 185 210 265 182 C330 160 370 178 410 172 L410 260 L-10 260 Z"
            fill="currentColor"
            fillOpacity="0.12"
          />
        </svg>
      );
    case "coast":
      return (
        <svg
          aria-hidden
          viewBox="0 0 400 260"
          preserveAspectRatio="xMidYMid slice"
          className="pointer-events-none absolute inset-0 size-full text-surface-foreground"
        >
          <circle cx="315" cy="72" r="38" fill="currentColor" fillOpacity="0.15" />
          <circle cx="315" cy="72" r="56" stroke="currentColor" strokeOpacity="0.12" strokeWidth="1" fill="none" />
          <path
            d="M0 168 Q80 144 160 168 T320 162 T400 168 L400 260 L0 260 Z"
            fill="currentColor"
            fillOpacity="0.1"
          />
          <path
            d="M0 198 Q90 176 180 198 T360 194 T400 198 L400 260 L0 260 Z"
            fill="currentColor"
            fillOpacity="0.12"
          />
          <path
            d="M18 148 Q110 132 200 148 T388 144"
            stroke="currentColor"
            strokeOpacity="0.2"
            strokeWidth="1.25"
            strokeDasharray="4 4"
            fill="none"
          />
        </svg>
      );
    case "heritage":
      return (
        <svg
          aria-hidden
          viewBox="0 0 400 260"
          preserveAspectRatio="xMidYMid slice"
          className="pointer-events-none absolute inset-0 size-full text-surface-foreground"
        >
          {/* Curved Vietnamese tiled eaves & lantern halo */}
          <circle cx="300" cy="82" r="30" fill="currentColor" fillOpacity="0.16" />
          <path
            d="M70 156 Q200 108 330 156"
            stroke="currentColor"
            strokeOpacity="0.24"
            strokeWidth="2"
            fill="none"
          />
          <path
            d="M36 188 Q200 132 364 188 L364 260 L36 260 Z"
            fill="currentColor"
            fillOpacity="0.11"
          />
          <path
            d="M115 170 V260 M200 156 V260 M285 170 V260"
            stroke="currentColor"
            strokeOpacity="0.16"
            strokeWidth="1.5"
          />
        </svg>
      );
    case "delta":
      return (
        <svg
          aria-hidden
          viewBox="0 0 400 260"
          preserveAspectRatio="xMidYMid slice"
          className="pointer-events-none absolute inset-0 size-full text-surface-foreground"
        >
          <path
            d="M-10 92 C90 116 140 62 240 94 C310 116 360 88 410 102"
            stroke="currentColor"
            strokeOpacity="0.2"
            strokeWidth="18"
            fill="none"
          />
          <path
            d="M-10 148 C100 176 160 120 260 152 C330 174 370 142 410 158"
            stroke="currentColor"
            strokeOpacity="0.15"
            strokeWidth="26"
            fill="none"
          />
          <path
            d="M-10 212 C110 190 190 230 300 202 C355 188 385 204 410 196 L410 260 L-10 260 Z"
            fill="currentColor"
            fillOpacity="0.13"
          />
        </svg>
      );
    case "city":
    default:
      return (
        <svg
          aria-hidden
          viewBox="0 0 400 260"
          preserveAspectRatio="xMidYMid slice"
          className="pointer-events-none absolute inset-0 size-full text-surface-foreground"
        >
          {/* Architectural Indochine window arches & boulevard grid */}
          <rect x="236" y="64" width="44" height="196" rx="22" fill="currentColor" fillOpacity="0.11" />
          <rect x="294" y="96" width="44" height="164" rx="22" fill="currentColor" fillOpacity="0.14" />
          <rect x="178" y="114" width="44" height="146" rx="22" fill="currentColor" fillOpacity="0.09" />
          <path
            d="M0 192 H400 M0 224 H400"
            stroke="currentColor"
            strokeOpacity="0.16"
            strokeWidth="1"
            strokeDasharray="3 4"
          />
        </svg>
      );
  }
}

