/**
 * Google Maps Embed API (free, unlimited). Needs a browser key restricted by HTTP referrer to the
 * Maps Embed API only; never the server's Places key. Renders nothing when the key is not set.
 */
const embedKey = process.env.NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY;

type MapEmbedProps = { googlePlaceId: string; title: string; lang: string };

export function MapEmbed({ googlePlaceId, title, lang }: MapEmbedProps) {
  if (!embedKey) return null;
  const src = `https://www.google.com/maps/embed/v1/place?${new URLSearchParams({
    key: embedKey,
    q: `place_id:${googlePlaceId}`,
    language: lang,
    region: "VN",
  })}`;
  return (
    <iframe
      title={title}
      src={src}
      loading="lazy"
      referrerPolicy="strict-origin-when-cross-origin"
      allowFullScreen
      className="aspect-16/10 w-full rounded-2xl border border-border bg-muted"
    />
  );
}

export const hasMapEmbed = Boolean(embedKey);
