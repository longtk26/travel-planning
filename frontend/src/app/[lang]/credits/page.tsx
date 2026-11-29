import type { Metadata } from "next";
import { Suspense } from "react";
import { connection } from "next/server";
import { Container } from "@/components/layout/Container";
import { fetchDestinations } from "@/features/destinations/api/destinations-api";
import type { TLocale } from "@/i18n/config";
import { getDictionary, type TDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/credits">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  return { title: dict.credits.title };
}

/**
 * Destination photos are free-licence photos from Wikimedia Commons (CC BY, CC BY-SA, CC0). The licences ask for the
 * author, the licence and the source to be credited; this page does that for every photo, so the photos stay clean.
 */
export default function CreditsPage(props: Props) {
  return (
    <Container className="flex max-w-3xl flex-col gap-6 pt-8 sm:pt-12">
      <Suspense fallback={null}>
        <Credits {...props} />
      </Suspense>
    </Container>
  );
}

async function Credits({ params }: Props) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  await connection(); // Live data: render at request time, never during `next build`.
  const { items } = await fetchDestinations(lang, "");
  const photos = items.filter((d) => d.hero_image_url && d.hero_image_credit);
  return (
    <>
      <div className="flex flex-col gap-2">
        <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">{dict.credits.title}</h1>
        <p className="text-sm leading-relaxed text-muted-foreground">{dict.credits.intro}</p>
      </div>
      <CreditList photos={photos} dict={dict} />
    </>
  );
}

function CreditList({ photos, dict }: { photos: Awaited<ReturnType<typeof fetchDestinations>>["items"]; dict: TDictionary }) {
  return (
    <ul className="flex flex-col divide-y divide-border rounded-2xl border border-border bg-card">
      {photos.map((d) => {
        const c = d.hero_image_credit!;
        return (
          <li key={d.id} className="flex items-center gap-4 px-4 py-3">
            {/* Our own copy of the photo, as shown on the site. */}
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src={d.hero_image_url} alt="" loading="lazy" className="size-14 shrink-0 rounded-lg object-cover" />
            <div className="flex min-w-0 flex-col gap-0.5 text-sm">
              <span className="font-semibold text-foreground">{d.name}</span>
              <span className="text-muted-foreground">
                <a href={c.source_url} target="_blank" rel="noopener noreferrer" className="text-foreground underline-offset-2 hover:underline">
                  {c.author}
                </a>
                {" · "}
                <a href={c.license_url || c.source_url} target="_blank" rel="noopener noreferrer license" className="underline-offset-2 hover:underline">
                  {c.license}
                </a>
                {" · "}
                {dict.credits.source}
              </span>
            </div>
          </li>
        );
      })}
    </ul>
  );
}
