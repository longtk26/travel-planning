"use client";

import type { ComponentProps, ReactNode } from "react";
import { Controller, useWatch, type Control } from "react-hook-form";
import { ArrowLeft, ArrowRight, CalendarDays, Loader2, Minus, Plus, Sparkles, Users, Wallet } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import type { TPlaceCategory } from "@/features/places/types";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import { durationLabel, formatTripDates } from "../format";
import { useTripSetup } from "../hooks/use-trip-setup";
import { durationPresets, presetDuration, type TDurationPreset, type TTripSetupValues } from "../schemas/trip-setup";
import { interests, type TBudgetLevel, type TInterest, type TOriginCity, type TPace } from "../types";
import { MustVisitPicker } from "./MustVisitPicker";

export type TPlanStrings = TDictionary["plan"] & { categories: Record<TPlaceCategory, string> };

type TripSetupWizardProps = {
  lang: TLocale;
  destination: { slug: string; name: string };
  strings: TPlanStrings;
};

const stepTitles = (s: TPlanStrings) => [s.whenTitle, s.whoTitle, s.styleTitle, s.likesTitle];

export function TripSetupWizard({ lang, destination, strings }: TripSetupWizardProps) {
  const wizard = useTripSetup(lang, destination.slug, strings.errors);
  const { form, step, totalSteps } = wizard;
  const titles = stepTitles(strings);

  return (
    <div className="grid gap-8 lg:grid-cols-[minmax(0,1.5fr)_minmax(0,0.85fr)] lg:items-start lg:gap-10">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (wizard.isLastStep) void wizard.submit();
          else void wizard.next();
        }}
        className="flex flex-col gap-6"
        noValidate
      >
        <ol className="grid grid-cols-4 gap-2" aria-label={t(strings.step, { current: step + 1, total: totalSteps })}>
          {titles.map((title, index) => (
            <li key={title} className="flex flex-col gap-2" aria-current={index === step ? "step" : undefined}>
              <span className={cn("h-1 rounded-full", index <= step ? "bg-primary" : "bg-border")} />
              <span
                className={cn(
                  "hidden text-xs font-medium sm:block",
                  index === step ? "text-foreground" : "text-muted-foreground",
                )}
              >
                {title}
              </span>
            </li>
          ))}
        </ol>

        <section className="flex flex-col gap-6 rounded-2xl border border-border bg-card p-5 shadow-2xs sm:p-7">
          <div className="flex flex-col gap-1">
            <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">
              {t(strings.step, { current: step + 1, total: totalSteps })}
            </span>
            <h2 className="font-display text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">
              {titles[step]}
            </h2>
          </div>

          {step === 0 && <WhenStep wizard={wizard} strings={strings} />}
          {step === 1 && <WhoStep wizard={wizard} strings={strings} />}
          {step === 2 && <StyleStep wizard={wizard} strings={strings} />}
          {step === 3 && (
            <div className="flex flex-col gap-7">
              <Field label={strings.interests} hint={strings.interestsHint}>
                <Controller
                  control={form.control}
                  name="interests"
                  render={({ field }) => (
                    <ToggleGroup
                      type="multiple"
                      value={field.value}
                      onValueChange={(v) => field.onChange(v as TInterest[])}
                      className="flex w-full flex-wrap justify-start"
                      variant="outline"
                    >
                      {interests.map((interest) => (
                        <ToggleGroupItem key={interest} value={interest} className={stampClass}>
                          {strings.interestLabels[interest]}
                        </ToggleGroupItem>
                      ))}
                    </ToggleGroup>
                  )}
                />
              </Field>
              <Field label={strings.mustVisit} hint={strings.mustVisitHint}>
                <Controller
                  control={form.control}
                  name="mustVisit"
                  render={({ field }) => (
                    <MustVisitPicker
                      destinationSlug={destination.slug}
                      lang={lang}
                      value={field.value}
                      onChange={field.onChange}
                      strings={{
                        search: t(strings.searchPlaces, { name: destination.name }),
                        noResults: strings.noResults,
                        selected: strings.selected,
                        categories: strings.categories,
                      }}
                    />
                  )}
                />
              </Field>
            </div>
          )}

          {wizard.submitError && (
            <p role="alert" className="rounded-xl border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive">
              {t(strings.errors.generic, { message: wizard.submitError })}
            </p>
          )}

          <div className="ticket-divider flex items-center justify-between gap-3 pt-5">
            <Button
              type="button"
              variant="outline"
              size="lg"
              onClick={wizard.back}
              disabled={step === 0}
              className="h-11 rounded-xl px-4"
            >
              <ArrowLeft data-icon="inline-start" />
              {strings.prev}
            </Button>
            <Button type="submit" size="lg" disabled={wizard.isSubmitting} className="h-11 rounded-xl px-5 font-semibold">
              {wizard.isSubmitting ? (
                <>
                  <Loader2 data-icon="inline-start" className="animate-spin" />
                  {strings.submitting}
                </>
              ) : wizard.isLastStep ? (
                <>
                  <Sparkles data-icon="inline-start" />
                  {strings.submit}
                </>
              ) : (
                <>
                  {strings.next}
                  <ArrowRight data-icon="inline-end" />
                </>
              )}
            </Button>
          </div>
        </section>
      </form>

      <TripTicket lang={lang} destinationName={destination.name} control={form.control} strings={strings} />
    </div>
  );
}

type TWizard = ReturnType<typeof useTripSetup>;

const stampClass =
  "h-9 rounded-lg border-border bg-card px-3 text-sm font-medium data-[state=on]:border-foreground data-[state=on]:bg-foreground data-[state=on]:text-background";

const cardChoiceClass =
  "flex h-auto min-h-16 flex-1 basis-40 flex-col items-start justify-center gap-0.5 rounded-xl border-border bg-card px-4 py-3 text-left whitespace-normal data-[state=on]:border-primary data-[state=on]:bg-secondary/60";

function Field({ label, hint, error, htmlFor, children }: { label: string; hint?: string; error?: string; htmlFor?: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-2.5">
      <div className="flex flex-col gap-0.5">
        <Label htmlFor={htmlFor} className="text-sm font-semibold text-foreground">
          {label}
        </Label>
        {hint && <p className="text-xs leading-relaxed text-muted-foreground">{hint}</p>}
      </div>
      {children}
      {error && (
        <p role="alert" className="text-xs font-medium text-destructive">
          {error}
        </p>
      )}
    </div>
  );
}

function WhenStep({ wizard, strings }: { wizard: TWizard; strings: TPlanStrings }) {
  const { form } = wizard;
  const preset = useWatch({ control: form.control, name: "preset" });
  const errors = form.formState.errors;
  const presetText = (p: TDurationPreset) =>
    p === "custom"
      ? strings.custom
      : durationLabel(strings.presetLabel, strings.dayTrip, presetDuration[p].days, presetDuration[p].nights);

  return (
    <div className="flex flex-col gap-7">
      <Field label={strings.startDate} htmlFor="start-date" error={errors.startDate?.message}>
        <Input
          id="start-date"
          type="date"
          min={wizard.today}
          {...form.register("startDate")}
          className="h-11 max-w-56 rounded-xl bg-card font-mono tabular-nums"
        />
      </Field>

      <Field label={strings.duration} error={errors.days?.message ?? errors.nights?.message}>
        <ToggleGroup
          type="single"
          value={preset}
          onValueChange={(v) => v && wizard.choosePreset(v as TDurationPreset)}
          variant="outline"
          className="flex w-full flex-wrap justify-start"
        >
          {durationPresets.map((p) => (
            <ToggleGroupItem key={p} value={p} className={cn(stampClass, "font-mono tabular-nums")}>
              {presetText(p)}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        {preset === "custom" && (
          <div className="flex flex-wrap gap-4 pt-1">
            <NumberField id="days" label={strings.days} min={1} max={10} {...form.register("days", { valueAsNumber: true })} />
            <NumberField id="nights" label={strings.nights} min={0} max={10} {...form.register("nights", { valueAsNumber: true })} />
          </div>
        )}
      </Field>

      <Field label={`${strings.arriveTime} · ${strings.departTime}`} hint={strings.timesHint} error={errors.departTime?.message}>
        <div className="flex flex-wrap gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="arrive" className="text-xs text-muted-foreground">
              {strings.arriveTime}
            </Label>
            <Input id="arrive" type="time" {...form.register("arriveTime")} className="h-11 w-36 rounded-xl bg-card font-mono" />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="depart" className="text-xs text-muted-foreground">
              {strings.departTime}
            </Label>
            <Input id="depart" type="time" {...form.register("departTime")} className="h-11 w-36 rounded-xl bg-card font-mono" />
          </div>
        </div>
      </Field>
    </div>
  );
}

function NumberField({ id, label, ...props }: { id: string; label: string } & ComponentProps<"input">) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id} className="text-xs text-muted-foreground">
        {label}
      </Label>
      <Input id={id} type="number" inputMode="numeric" className="h-11 w-24 rounded-xl bg-card font-mono tabular-nums" {...props} />
    </div>
  );
}

function WhoStep({ wizard, strings }: { wizard: TWizard; strings: TPlanStrings }) {
  const { form } = wizard;
  const errors = form.formState.errors;
  return (
    <div className="flex flex-col gap-7">
      <Field label={strings.origin}>
        <Controller
          control={form.control}
          name="originCity"
          render={({ field }) => (
            <ToggleGroup
              type="single"
              value={field.value}
              onValueChange={(v) => v && field.onChange(v as TOriginCity)}
              variant="outline"
              className="flex w-full flex-wrap justify-start"
            >
              {(["hcm", "hanoi", "other"] as const).map((o) => (
                <ToggleGroupItem key={o} value={o} className={stampClass}>
                  {strings.origins[o]}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          )}
        />
      </Field>
      <Field label={strings.partySize} htmlFor="party" error={errors.partySize?.message}>
        <Controller
          control={form.control}
          name="partySize"
          render={({ field }) => (
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="size-11 rounded-xl"
                onClick={() => field.onChange(Math.max(1, (field.value || 1) - 1))}
                aria-label="-1"
              >
                <Minus />
              </Button>
              <Input
                id="party"
                type="number"
                inputMode="numeric"
                min={1}
                max={30}
                value={Number.isNaN(field.value) ? "" : field.value}
                onChange={(e) => field.onChange(e.target.valueAsNumber)}
                onBlur={field.onBlur}
                className="h-11 w-20 rounded-xl bg-card text-center font-mono text-base tabular-nums"
              />
              <Button
                type="button"
                variant="outline"
                size="icon"
                className="size-11 rounded-xl"
                onClick={() => field.onChange(Math.min(30, (field.value || 0) + 1))}
                aria-label="+1"
              >
                <Plus />
              </Button>
            </div>
          )}
        />
      </Field>
    </div>
  );
}

function StyleStep({ wizard, strings }: { wizard: TWizard; strings: TPlanStrings }) {
  const { form } = wizard;
  return (
    <div className="flex flex-col gap-7">
      <Field label={strings.budget}>
        <Controller
          control={form.control}
          name="budgetLevel"
          render={({ field }) => (
            <ToggleGroup
              type="single"
              value={field.value}
              onValueChange={(v) => v && field.onChange(v as TBudgetLevel)}
              variant="outline"
              className="flex w-full flex-wrap"
            >
              {(["budget", "mid", "premium"] as const).map((b) => (
                <ToggleGroupItem key={b} value={b} className={cardChoiceClass}>
                  <span className="text-sm font-semibold text-foreground">{strings.budgets[b]}</span>
                  <span className="text-xs font-normal text-muted-foreground">{strings.budgetHints[b]}</span>
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          )}
        />
      </Field>
      <Field label={strings.pace}>
        <Controller
          control={form.control}
          name="pace"
          render={({ field }) => (
            <ToggleGroup
              type="single"
              value={field.value}
              onValueChange={(v) => v && field.onChange(v as TPace)}
              variant="outline"
              className="flex w-full flex-wrap"
            >
              {(["relaxed", "balanced", "packed"] as const).map((p) => (
                <ToggleGroupItem key={p} value={p} className={cardChoiceClass}>
                  <span className="text-sm font-semibold text-foreground">{strings.paces[p]}</span>
                  <span className="text-xs font-normal text-muted-foreground">{strings.paceHints[p]}</span>
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          )}
        />
      </Field>
    </div>
  );
}

/** Live summary of the answers, styled as a ticket stub. */
function TripTicket({
  lang,
  destinationName,
  control,
  strings,
}: {
  lang: TLocale;
  destinationName: string;
  control: Control<TTripSetupValues>;
  strings: TPlanStrings;
}) {
  const values = useWatch({ control });
  const days = values.days && !Number.isNaN(values.days) ? values.days : 1;
  const nights = values.nights && !Number.isNaN(values.nights) ? values.nights : 0;
  const rows: { icon: ReactNode; label: string; value: string }[] = [
    {
      icon: <CalendarDays className="size-4 text-primary" />,
      label: strings.whenTitle,
      value: values.startDate
        ? `${durationLabel(strings.presetLabel, strings.dayTrip, days, nights)} · ${formatTripDates(lang, values.startDate, days)}`
        : "–",
    },
    {
      icon: <Users className="size-4 text-primary" />,
      label: strings.partySize,
      value: `${t(strings.people, { count: values.partySize || 1 })} · ${values.originCity ? strings.origins[values.originCity] : ""}`,
    },
    {
      icon: <Wallet className="size-4 text-pine" />,
      label: strings.styleTitle,
      value: `${values.budgetLevel ? strings.budgets[values.budgetLevel] : ""} · ${values.pace ? strings.paces[values.pace] : ""}`,
    },
  ];
  return (
    <aside className="flex flex-col gap-4 rounded-2xl border border-border bg-card p-5 shadow-2xs lg:sticky lg:top-24">
      <div className="flex items-baseline justify-between gap-2">
        <span className="font-display text-2xl font-semibold text-foreground">{destinationName}</span>
        <span className="font-mono text-[0.68rem] tracking-[0.14em] uppercase text-muted-foreground">Đi Đâu</span>
      </div>
      <dl className="ticket-divider flex flex-col gap-3.5 pt-4">
        {rows.map((row) => (
          <div key={row.label} className="flex flex-col gap-0.5">
            <dt className="flex items-center gap-1.5 text-xs text-muted-foreground">
              <span aria-hidden>{row.icon}</span>
              {row.label}
            </dt>
            <dd className="font-mono text-sm font-semibold tabular-nums text-foreground">{row.value}</dd>
          </div>
        ))}
      </dl>
      {((values.interests?.length ?? 0) > 0 || (values.mustVisit?.length ?? 0) > 0) && (
        <div className="ticket-divider flex flex-wrap gap-1.5 pt-4">
          {values.interests?.map((i) => (
            <span key={i} className="rounded-md bg-muted px-2 py-0.5 text-xs text-muted-foreground">
              {strings.interestLabels[i]}
            </span>
          ))}
          {values.mustVisit?.map((p) =>
            p?.id && p.name ? (
              <span key={p.id} className="rounded-md bg-secondary px-2 py-0.5 text-xs font-medium text-secondary-foreground">
                ★ {p.name}
              </span>
            ) : null,
          )}
        </div>
      )}
    </aside>
  );
}
