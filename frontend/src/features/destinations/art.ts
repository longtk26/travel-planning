export type TDestinationRegion = "north" | "central" | "south";

export type TDestinationMotif = "karst" | "highland" | "coast" | "heritage" | "city" | "delta";

export type TPosterTone = "terracotta" | "pine" | "bay" | "ochre" | "imperial" | "espresso";

export type TDestinationArt = {
  region: TDestinationRegion;
  motif: TDestinationMotif;
  tone: TPosterTone;
  coords: string;
};

const artBySlug: Record<string, TDestinationArt> = {
  "ha-noi": { region: "north", motif: "city", tone: "terracotta", coords: "21.03°N · 105.85°E" },
  "ha-long": { region: "north", motif: "karst", tone: "bay", coords: "20.93°N · 107.08°E" },
  "sa-pa": { region: "north", motif: "highland", tone: "pine", coords: "22.34°N · 103.84°E" },
  "ninh-binh": { region: "north", motif: "karst", tone: "pine", coords: "20.25°N · 105.97°E" },
  "phong-nha": { region: "central", motif: "karst", tone: "espresso", coords: "17.59°N · 106.28°E" },
  hue: { region: "central", motif: "heritage", tone: "imperial", coords: "16.46°N · 107.59°E" },
  "da-nang": { region: "central", motif: "coast", tone: "bay", coords: "16.05°N · 108.20°E" },
  "hoi-an": { region: "central", motif: "heritage", tone: "ochre", coords: "15.88°N · 108.33°E" },
  "quy-nhon": { region: "central", motif: "coast", tone: "terracotta", coords: "13.78°N · 109.22°E" },
  "nha-trang": { region: "central", motif: "coast", tone: "bay", coords: "12.24°N · 109.19°E" },
  "da-lat": { region: "central", motif: "highland", tone: "pine", coords: "11.94°N · 108.46°E" },
  "mui-ne": { region: "central", motif: "coast", tone: "ochre", coords: "10.93°N · 108.29°E" },
  "tp-ho-chi-minh": { region: "south", motif: "city", tone: "espresso", coords: "10.78°N · 106.70°E" },
  "vung-tau": { region: "south", motif: "coast", tone: "terracotta", coords: "10.35°N · 107.08°E" },
  "can-tho": { region: "south", motif: "delta", tone: "pine", coords: "10.04°N · 105.75°E" },
  "phu-quoc": { region: "south", motif: "coast", tone: "bay", coords: "10.29°N · 103.98°E" },
};

const fallbackTones: TPosterTone[] = ["terracotta", "pine", "bay", "ochre", "imperial", "espresso"];
const fallbackMotifs: TDestinationMotif[] = ["highland", "coast", "karst", "heritage", "city", "delta"];

function hashSlug(input: string): number {
  let hash = 0;
  for (let i = 0; i < input.length; i += 1) {
    hash = (hash * 31 + input.charCodeAt(i)) | 0;
  }
  return Math.abs(hash);
}

export function getDestinationArt(slug: string): TDestinationArt {
  if (artBySlug[slug]) return artBySlug[slug];
  const h = hashSlug(slug);
  return {
    region: "central",
    motif: fallbackMotifs[h % fallbackMotifs.length],
    tone: fallbackTones[h % fallbackTones.length],
    coords: "", // not a curated destination: it may be anywhere
  };
}

export const posterToneClass: Record<TPosterTone, string> = {
  terracotta: "bg-poster-terracotta",
  pine: "bg-poster-pine",
  bay: "bg-poster-bay",
  ochre: "bg-poster-ochre",
  imperial: "bg-poster-imperial",
  espresso: "bg-poster-espresso",
};
