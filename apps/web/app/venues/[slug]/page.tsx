import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { Availability } from "@/components/availability";
import { getVenue, photoUrl, type VenueProfile } from "@/lib/api";
import {
  capitalize,
  DAYS,
  formatDays,
  formatHours,
  formatPeso,
} from "@/lib/format";

type Props = PageProps<"/venues/[slug]">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const venue = await getVenue((await params).slug);
  if (!venue) return { title: "Venue not found" };
  return {
    title: `${venue.name}, ${venue.city}`,
    description: `Open hours, rates and courts at ${venue.name} in ${venue.city}, Metro Manila.`,
  };
}

export default function VenuePage({ params, searchParams }: Props) {
  return (
    <div className="mx-auto max-w-5xl px-4 py-8">
      <Suspense fallback={<p className="text-muted">Loading venue…</p>}>
        <Venue params={params} searchParams={searchParams} />
      </Suspense>
    </div>
  );
}

async function Venue({ params, searchParams }: Props) {
  const venue = await getVenue((await params).slug);
  if (!venue) notFound();

  const address = [venue.addressLine, venue.barangay, venue.city, venue.postalCode]
    .filter(Boolean)
    .join(", ");
  const mapUrl = `https://www.google.com/maps/search/?api=1&query=${venue.latitude},${venue.longitude}`;

  return (
    <>
      <Link
        href={`/courts?city=${venue.citySlug}`}
        className="inline-flex min-h-11 items-center underline"
      >
        All courts in {venue.city}
      </Link>
      <h1 className="mt-2 text-4xl font-extrabold text-balance sm:text-5xl">
        {venue.name}
      </h1>
      <p className="mt-2 text-muted">
        {address}{" "}
        <a href={mapUrl} target="_blank" rel="noreferrer" className="inline-block py-2 text-ink underline">
          View map
        </a>
      </p>
      {venue.photos.map((photo) => (
        <figure key={photo.key} className="mt-6">
          <Image
            src={photoUrl(photo)}
            alt={photo.caption}
            width={photo.width}
            height={photo.height}
            sizes="(min-width: 1024px) 992px, 100vw"
            loading="eager"
            className="aspect-[3/2] w-full rounded-lg object-cover sm:aspect-[2/1]"
          />
          {photo.credit && (
            <figcaption className="mt-2 text-sm text-muted">
              Photo:{" "}
              <a href={photo.sourceUrl} target="_blank" rel="noreferrer" className="underline">
                {photo.credit}
              </a>
            </figcaption>
          )}
        </figure>
      ))}
      {venue.description && <p className="mt-4 max-w-prose">{venue.description}</p>}
      <Channels channels={venue.channels} />

      <section className="mt-12">
        <h2 className="mb-3 text-4xl font-extrabold">Find a free slot</h2>
        <Suspense fallback={<p className="min-h-96 text-muted">Loading slots…</p>}>
          <Availability slug={venue.slug} searchParams={searchParams} />
        </Suspense>
      </section>

      <div className="mt-10 grid gap-10 md:grid-cols-2">
        <section>
          <h2 className="mb-3 text-2xl font-bold">Rates per court per hour</h2>
          {venue.rates.length === 0 && <p>Ask the venue for rates.</p>}
          <ul className="divide-y divide-line border-y border-line">
            {venue.rates.map((rate) => (
              <li
                key={`${rate.band}-${rate.daysMask}-${rate.startHour}`}
                className="flex items-center justify-between gap-4 py-3"
              >
                <span>
                  <span className="font-semibold">
                    {rate.band === "peak" ? "Peak" : "Off-peak"}
                  </span>
                  <span className="block text-muted">
                    {formatDays(rate.daysMask)},{" "}
                    {formatHours(rate.startHour, rate.endHour)}
                    {rate.band === "off_peak" && ", outside peak hours"}
                  </span>
                </span>
                <span className="text-2xl font-bold">{formatPeso(rate.pricePhp)}</span>
              </li>
            ))}
          </ul>
        </section>

        <section>
          <h2 className="mb-3 text-2xl font-bold">Open hours</h2>
          <dl className="divide-y divide-line border-y border-line">
            {venue.hours.map((h) => (
              <div key={h.dayOfWeek} className="flex justify-between py-2">
                <dt>{DAYS[h.dayOfWeek]}</dt>
                <dd>
                  {h.isClosed || h.openHour === null || h.closeHour === null
                    ? "Closed"
                    : formatHours(h.openHour, h.closeHour)}
                </dd>
              </div>
            ))}
          </dl>
          <p className="mt-2 text-sm text-muted">
            Philippine time. Open hours do not mean a court is free, so check
            with the venue before you go.
          </p>
        </section>

        <section>
          <h2 className="mb-3 text-2xl font-bold">Courts</h2>
          <ul className="divide-y divide-line border-y border-line">
            {venue.courts.map((court) => (
              <li key={court.name} className="py-3">
                <span className="font-semibold">{court.name}</span>
                <span className="block text-muted">
                  {[
                    capitalize(court.setting),
                    court.surface !== "other" && court.surface.replace("_", " "),
                    court.hasLights && "with lights",
                  ]
                    .filter(Boolean)
                    .join(", ")}
                </span>
                {court.notes && <span className="block">{court.notes}</span>}
              </li>
            ))}
          </ul>
        </section>

        {venue.amenities.length > 0 && (
          <section>
            <h2 className="mb-3 text-2xl font-bold">Amenities</h2>
            <ul className="flex flex-wrap gap-2">
              {venue.amenities.map((a) => (
                <li key={a.code} className="rounded-md border border-line bg-surface px-3 py-2">
                  {a.label}
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
    </>
  );
}

function Channels({ channels }: Pick<VenueProfile, "channels">) {
  // Only link to addresses that are safe to open.
  const links = channels.flatMap((c) => {
    if (c.kind === "phone") return [{ ...c, href: `tel:${c.value.replace(/[^\d+]/g, "")}` }];
    return /^https?:\/\//.test(c.value) ? [{ ...c, href: c.value }] : [];
  });
  if (links.length === 0) return null;
  return (
    <div className="mt-6 flex flex-wrap gap-3">
      {links.map((c) => (
        <a
          key={`${c.kind}-${c.value}`}
          href={c.href}
          rel="noreferrer"
          className="inline-flex min-h-12 items-center rounded-md bg-accent px-6 font-semibold text-accent-ink"
        >
          Contact venue: {(c.label || c.kind).toLowerCase()}
        </a>
      ))}
    </div>
  );
}
