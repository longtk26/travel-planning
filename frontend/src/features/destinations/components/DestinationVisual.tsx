import { cn } from "@/lib/utils";

type DestinationVisualProps = {
  name: string;
  imageUrl: string;
  className?: string;
  priority?: boolean;
};

/**
 * Destination photo, or a typographic slate panel until a curated hero image is set
 * (`hero_image_url` in seeds/destinations.json).
 */
export function DestinationVisual({ name, imageUrl, className, priority = false }: DestinationVisualProps) {
  if (imageUrl) {
    return (
      // Curated images come from arbitrary hosts; plain <img> avoids an allow-list for now.
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={imageUrl}
        alt={name}
        loading={priority ? "eager" : "lazy"}
        fetchPriority={priority ? "high" : "auto"}
        className={cn("size-full rounded-2xl object-cover", className)}
      />
    );
  }
  return (
    <div
      role="img"
      aria-label={name}
      className={cn(
        "flex size-full items-end overflow-hidden rounded-2xl bg-surface p-6 text-surface-foreground",
        className,
      )}
    >
      <span className="text-5xl leading-none font-bold tracking-tight opacity-90 sm:text-6xl">{name}</span>
    </div>
  );
}
