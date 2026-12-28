import { io } from "next/cache";
import Link from "next/link";
import { getVenue, searchVenues } from "@/lib/api";
import { DAYS, formatHour, formatHours, formatPeso } from "@/lib/format";
import { type Block, dayBlocks, manilaTime } from "@/lib/schedule";

export const TOP_COUNT = 5;

const HATCH =
  "bg-[repeating-linear-gradient(135deg,var(--line)_0_2px,transparent_2px_8px)]";

/** The venues with the most courts, with today's open hours and rates. */
export async function TopCourts() {
  const { items } = await searchVenues({
    city: "",
    q: "",
    page: 1,
    pageSize: TOP_COUNT,
    sort: "courts",
  });
  const profiles = await Promise.all(items.map((v) => getVenue(v.slug)));
  const venues = profiles.filter((v) => v !== null);

  await io();
  const now = manilaTime(new Date());
  const rows = venues.map((venue) => ({ venue, blocks: dayBlocks(venue, now.day) }));
  const all = rows.flatMap((r) => r.blocks);
  const first = Math.min(6, ...all.map((b) => b.start));
  const last = Math.max(22, ...all.map((b) => b.end));
  const count = last - first;
  const percent = (hour: number) => `${((hour - first) / count) * 100}%`;
  const showNow = now.hour >= first && now.hour < last;

  if (rows.length === 0) {
    return <p className="p-6 text-muted">No courts are listed yet.</p>;
  }

  return (
    <>
      <div
        role="region"
        aria-label={`Open hours and rates for ${DAYS[now.day]}`}
        tabIndex={0}
        className="overflow-x-auto"
      >
        <div className="min-w-[58rem]">
          <div className="flex" aria-hidden="true">
            <div className="sticky left-0 z-20 w-40 shrink-0 bg-surface pl-4 font-semibold sm:w-60 sm:pl-6">
              {DAYS[now.day]}
            </div>
            <div className="relative mr-4 h-7 flex-1 text-sm text-muted sm:mr-6">
              {Array.from({ length: Math.ceil(count / 2) }, (_, i) => first + i * 2).map(
                (hour) => (
                  <span
                    key={hour}
                    className="absolute whitespace-nowrap"
                    style={{ left: percent(hour) }}
                  >
                    {formatHour(hour)}
                  </span>
                ),
              )}
            </div>
          </div>
          <ol>
            {rows.map(({ venue, blocks }, i) => (
              <li key={venue.slug} className="flex border-t border-line">
                <div className="sticky left-0 z-20 flex w-40 shrink-0 items-center gap-3 bg-surface py-3 pr-3 pl-4 sm:w-60 sm:pl-6">
                  <span className="hidden w-5 shrink-0 text-2xl font-bold text-muted sm:block">
                    {i + 1}
                  </span>
                  <div className="min-w-0">
                    <Link
                      href={`/venues/${venue.slug}`}
                      className="block leading-snug font-semibold hover:underline"
                    >
                      {venue.name}
                    </Link>
                    <p className="text-sm text-muted">
                      {venue.courts.length}{" "}
                      {venue.courts.length === 1 ? "court" : "courts"}, {venue.city}
                    </p>
                  </div>
                </div>
                <div className={`relative my-2 mr-4 flex-1 rounded-sm sm:mr-6 ${HATCH}`}>
                  {blocks.length === 0 && <span className="sr-only">Closed today</span>}
                  {blocks.map((block) => (
                    <Bar
                      key={block.start}
                      block={block}
                      left={percent(block.start)}
                      width={`${((block.end - block.start) / count) * 100}%`}
                    />
                  ))}
                  {showNow && (
                    <span
                      aria-hidden="true"
                      className="absolute -inset-y-2 z-10 w-[3px] bg-now ring-1 ring-surface"
                      style={{ left: percent(now.hour) }}
                    />
                  )}
                </div>
              </li>
            ))}
          </ol>
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-x-5 gap-y-2 border-t border-line px-4 py-4 text-sm sm:px-6">
        <Key swatch="bg-court" label="Off-peak" />
        <Key swatch="bg-accent" label="Peak" />
        <Key swatch={`border border-line ${HATCH}`} label="Closed" />
        {showNow && <Key swatch="!w-0.5 bg-now" label="Now" />}
        <p className="text-muted md:ml-auto">
          Open hours only. Ask the venue if a court is free.
        </p>
      </div>
    </>
  );
}

function Bar({ block, left, width }: { block: Block; left: string; width: string }) {
  const color =
    block.band === "peak"
      ? "bg-accent text-accent-ink"
      : block.band === "off_peak"
        ? "bg-court text-white"
        : "border border-line bg-page";
  const band = block.band === "peak" ? "Peak" : block.band ? "Off-peak" : "Open";
  const price = block.pricePhp === null ? "Ask for rate" : formatPeso(block.pricePhp);
  // One hour is too narrow for a long price. Leave it out rather than cut it off.
  const short = block.end - block.start === 1;
  const fits = !short || price.length <= 4;
  return (
    <div className="absolute inset-y-0 bg-surface px-px" style={{ left, width }}>
      <div
        className={`flex h-full items-center rounded-sm font-semibold whitespace-nowrap ${short ? "justify-center text-xs" : "px-2"} ${color}`}
        title={`${band}, ${formatHours(block.start, block.end)}, ${price}`}
      >
        <span className="sr-only">
          {band}, {formatHours(block.start, block.end)}, {price}
        </span>
        {fits && (
          // Stays beside the venue names while the board scrolls sideways.
          <span aria-hidden="true" className={short ? undefined : "sticky left-42 sm:left-62"}>
            {price}
          </span>
        )}
      </div>
    </div>
  );
}

function Key({ swatch, label }: { swatch: string; label: string }) {
  return (
    <span className="flex items-center gap-2">
      <span aria-hidden="true" className={`h-4 w-4 rounded-sm ${swatch}`} />
      {label}
    </span>
  );
}
