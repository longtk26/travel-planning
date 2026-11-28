import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { tripKeys } from "@/features/trips/query-keys";
import { saveTripStay } from "../api/stays-api";
import { stayKeys } from "../query-keys";

/** One-tap "choose this stay" from the itinerary's check-in block (E4-S2). */
export function useQuickStay(tripId: string, lang: string, messages: { saved: string; error: string }) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (stayId: string) =>
      saveTripStay(tripId, { accommodation_id: stayId, room_option: "", booked: false, actual_total_vnd: null, lang }),
    onSuccess: () => {
      toast.success(messages.saved);
      void queryClient.invalidateQueries({ queryKey: tripKeys.all });
      void queryClient.invalidateQueries({ queryKey: stayKeys.all });
    },
    onError: (error) => toast.error(error.message || messages.error),
  });
}
