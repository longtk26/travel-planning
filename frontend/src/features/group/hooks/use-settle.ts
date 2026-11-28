import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ApiError } from "@/lib/api-client";
import * as api from "../api/group-api";
import { readQrImage } from "../lib/read-qr";
import { groupKeys } from "../query-keys";
import type { TCosts, TPaymentInput } from "../types";

type TMessages = { saved: string; error: string; qrUnreadable: string };

/** Settle-up actions (Epic 7); each returns the whole costs view, written straight into the costs query. */
export function useSettle(tripId: string, lang: string, messages: TMessages) {
  const queryClient = useQueryClient();
  const key = groupKeys.costs(tripId, lang);
  const mutation = useMutation({
    mutationFn: (run: () => Promise<TCosts>) => run(),
    onSuccess: (next) => queryClient.setQueryData(key, next),
  });

  const [uploadingFor, setUploadingFor] = useState<string | null>(null);

  function act(run: () => Promise<TCosts>, success = messages.saved, onDone?: () => void, onSettled?: () => void) {
    mutation.mutate(run, {
      onSuccess: () => {
        toast.success(success);
        onDone?.();
      },
      onError: (e) => toast.error(e.message || messages.error),
      onSettled,
    });
  }

  /**
   * A bank QR is read in the browser and only its bank and account are sent. When the image is not a bank QR (an
   * e-wallet, or a code the browser cannot read), the image itself is kept instead, for this trip only.
   */
  function uploadQr(memberId: string, file: File, onDone?: () => void) {
    setUploadingFor(memberId);
    act(async () => {
      const { text, image } = await readQrImage(file);
      if (text) {
        try {
          return await api.setPayoutQR(tripId, memberId, text, lang);
        } catch (e) {
          if (!(e instanceof ApiError && e.status === 422)) throw e;
        }
      } else {
        toast.message(messages.qrUnreadable);
      }
      return api.setPayoutImage(tripId, memberId, image, lang);
    }, messages.saved, onDone, () => setUploadingFor(null));
  }

  return {
    busy: mutation.isPending,
    uploadingFor,
    uploadQr,
    setBank: (memberId: string, body: { bank_bin: string; account_number: string; account_name: string }, onDone?: () => void) =>
      act(() => api.setPayoutBank(tripId, memberId, body, lang), messages.saved, onDone),
    removePayout: (memberId: string, success: string) => act(() => api.deletePayout(tripId, memberId, lang), success),
    record: (body: Omit<TPaymentInput, "lang">, success: string, onDone?: () => void) =>
      act(() => api.recordPayment(tripId, { ...body, lang }), success, onDone),
    confirm: (paymentId: string, success: string) => act(() => api.confirmPayment(tripId, paymentId, lang), success),
    removePayment: (paymentId: string, success: string) => act(() => api.deletePayment(tripId, paymentId, lang), success),
  };
}

/** Banks for typing an account by hand; the list rarely changes. */
export function useBanks(enabled: boolean) {
  return useQuery({
    queryKey: ["banks"],
    queryFn: ({ signal }) => api.fetchBanks(signal),
    enabled,
    staleTime: 24 * 60 * 60 * 1000,
    select: (d) => d.items,
  });
}
