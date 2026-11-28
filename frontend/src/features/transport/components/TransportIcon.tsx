import {
  Bike,
  Bus,
  BusFront,
  Car,
  CarTaxiFront,
  Footprints,
  Hotel,
  Plane,
  Route,
  Ship,
  Smartphone,
  TrainFront,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";

const icons: Record<string, LucideIcon> = {
  flight: Plane,
  sleeper_bus: BusFront,
  limousine: Bus,
  train: TrainFront,
  ferry: Ship,
  combo: Route,
  shuttle_bus: Bus,
  operator_shuttle: BusFront,
  taxi: CarTaxiFront,
  ride_hailing: Smartphone,
  hotel_pickup: Hotel,
  walk: Footprints,
  motorbike_rental: Bike,
  car_with_driver: Car,
  car_rental: Car,
};

/** Transport modes use the monsoon (transit) lane of the palette. */
export function TransportIcon({ mode, className }: { mode: string; className?: string }) {
  const Icon = icons[mode] ?? Route;
  return <Icon className={cn("size-4 text-monsoon", className)} aria-hidden />;
}
