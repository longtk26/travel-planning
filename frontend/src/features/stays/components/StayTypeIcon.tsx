import { BedSingle, Castle, Hotel, House, Tent, TreePalm, type LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";

const icons: Record<string, LucideIcon> = {
  hotel: Hotel,
  homestay: House,
  villa: Castle,
  resort: TreePalm,
  hostel: BedSingle,
  glamping: Tent,
};

/** Stays use the pine lane (stay / positive), apart from terracotta actions and monsoon transit. */
export function StayTypeIcon({ type, className }: { type: string; className?: string }) {
  const Icon = icons[type] ?? Hotel;
  return <Icon className={cn("size-4 text-pine", className)} aria-hidden />;
}
