import { cn } from "@/lib/utils";

type BrandMarkProps = {
  className?: string;
};

/**
 * Geometric Vietnamese "Đ" fused with a two-stop route pin, styled like a vintage travel stamp.
 */
export function BrandMark({ className }: BrandMarkProps) {
  return (
    <span
      className={cn(
        "relative inline-flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-primary text-primary-foreground shadow-xs",
        className,
      )}
      aria-hidden
    >
      <svg viewBox="0 0 36 36" fill="none" className="size-full p-1">
        <rect
          x="1"
          y="1"
          width="34"
          height="34"
          rx="8"
          stroke="currentColor"
          strokeOpacity="0.28"
          strokeWidth="1"
          strokeDasharray="2 2"
        />
        <path
          d="M11 9.5h7.8c4.8 0 8.2 3.4 8.2 8.5s-3.4 8.5-8.2 8.5H11v-17Z"
          stroke="currentColor"
          strokeWidth="2.75"
          strokeLinejoin="round"
        />
        <path d="M7.2 18h9.8" stroke="currentColor" strokeWidth="2.75" strokeLinecap="round" />
        <circle cx="19.2" cy="18" r="2.25" fill="currentColor" />
      </svg>
    </span>
  );
}

type BrandWordmarkProps = {
  brand: string;
  tagline?: string;
  className?: string;
  compact?: boolean;
};

export function BrandWordmark({ brand, tagline, className, compact = false }: BrandWordmarkProps) {
  return (
    <span className={cn("inline-flex items-center gap-2.5", className)}>
      <BrandMark className={compact ? "size-8" : "size-9"} />
      <span className="flex flex-col leading-none">
        <span className={cn("font-display font-semibold tracking-tight text-foreground", compact ? "text-lg" : "text-xl")}>
          {brand}
          <span className="text-primary" aria-hidden>
            .
          </span>
        </span>
        {tagline && (
          <span className="mt-0.5 hidden font-mono text-[0.65rem] tracking-[0.12em] uppercase text-muted-foreground sm:inline">
            {tagline}
          </span>
        )}
      </span>
    </span>
  );
}
