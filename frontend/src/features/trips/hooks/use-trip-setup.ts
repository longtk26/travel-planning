import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { addDays, todayInVietnam } from "../format";
import { createTrip } from "../api/trips-api";
import {
  presetDuration,
  tripSetupSchema,
  tripSetupSteps,
  type TDurationPreset,
  type TTripSetupMessages,
  type TTripSetupValues,
} from "../schemas/trip-setup";

function nextSaturday(today: string): string {
  const [y, m, d] = today.split("-").map(Number);
  const weekday = new Date(Date.UTC(y, m - 1, d)).getUTCDay();
  return addDays(today, (6 - weekday + 7) % 7 || 7);
}

/**
 * Wizard state (E2-S1): one form across 4 steps, validated step by step. Submitting saves a draft trip
 * (the API sets its edit-token cookie) and opens the trip page, which starts generation.
 */
export function useTripSetup(lang: TLocale, destinationSlug: string, messages: TTripSetupMessages) {
  const router = useRouter();
  const today = useMemo(() => todayInVietnam(), []);
  const [step, setStep] = useState(0);

  const form = useForm<TTripSetupValues>({
    resolver: zodResolver(tripSetupSchema(messages, today)),
    mode: "onTouched",
    defaultValues: {
      startDate: nextSaturday(today),
      preset: "2",
      days: 2,
      nights: 1,
      arriveTime: "07:00",
      departTime: "18:00",
      originCity: "hcm",
      partySize: 2,
      budgetLevel: "mid",
      pace: "balanced",
      interests: [],
      mustVisit: [],
    },
  });

  const mutation = useMutation({
    mutationFn: (values: TTripSetupValues) =>
      createTrip({
        destination: destinationSlug,
        start_date: values.startDate,
        days: values.days,
        nights: values.nights,
        custom_duration: values.preset === "custom",
        origin_city: values.originCity,
        party_size: values.partySize,
        budget_level: values.budgetLevel,
        pace: values.pace,
        interests: values.interests,
        must_visit_place_ids: values.mustVisit.map((p) => p.id),
        arrive_time: values.arriveTime,
        depart_time: values.departTime,
        lang,
      }),
    onSuccess: (detail) => router.push(routes.trip(lang, detail.trip.id, "generate=1")),
  });

  function choosePreset(preset: TDurationPreset) {
    form.setValue("preset", preset, { shouldDirty: true });
    if (preset !== "custom") {
      const { days, nights } = presetDuration[preset];
      form.setValue("days", days, { shouldValidate: true });
      form.setValue("nights", nights, { shouldValidate: true });
    }
  }

  async function next() {
    const valid = await form.trigger([...tripSetupSteps[step]]);
    if (valid) setStep((s) => Math.min(s + 1, tripSetupSteps.length - 1));
  }

  const submit = form.handleSubmit((values) => mutation.mutate(values));

  return {
    form,
    step,
    totalSteps: tripSetupSteps.length,
    isLastStep: step === tripSetupSteps.length - 1,
    next,
    back: () => setStep((s) => Math.max(s - 1, 0)),
    choosePreset,
    submit,
    today,
    isSubmitting: mutation.isPending,
    submitError: mutation.error instanceof Error ? mutation.error.message : null,
  };
}
