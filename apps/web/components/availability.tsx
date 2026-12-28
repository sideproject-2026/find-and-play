import Link from "next/link";
import type { ReactNode } from "react";
import { SlotPicker } from "@/components/slot-picker";
import { getAvailability } from "@/lib/api";
import { addDays, dateParts, datesBetween, isDate } from "@/lib/dates";
import { first } from "@/lib/search";
import { parseChoice } from "@/lib/slots";

/** Each court's hourly slots for the date in the page's query string. */
export async function Availability({
  slug,
  searchParams,
}: {
  slug: string;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  const query = await searchParams;
  const asked = first(query.date);
  let data = isDate(asked) ? await getAvailability(slug, asked) : null;
  // A saved link can name a day that has passed, so fall back to today.
  const replaced = asked !== "" && data === null;
  data ??= await getAvailability(slug);
  if (!data) return null;

  const { courts, date } = data;
  // A slot that has started is past on every court. Leaving those hours out puts
  // the next free slot first, which matters most on a phone.
  const hours = data.hours
    .map((h, i) => ({ ...h, slots: courts.map((c) => c.slots[i]) }))
    .filter((h) => h.slots.some((s) => s !== "past"));
  const chosen = dateParts(date);
  const nextDay = dateParts(addDays(date, 1));
  const anyFree = hours.some((h) => h.slots.includes("free"));

  return (
    <>
      {replaced && (
        <p role="status" className="mb-4">
          That date can’t be shown, so this is today. You can look up to 14 days
          ahead.
        </p>
      )}
      <nav aria-label="Date" className="-mx-4 overflow-x-auto px-4 py-1">
        <ul className="flex gap-1.5">
          {datesBetween(data.firstDate, data.lastDate).map((d) => {
            const { weekday, day, month, full } = dateParts(d);
            const active = d === date;
            return (
              <li key={d} className="min-w-14 flex-1">
                <Link
                  href={`/venues/${slug}?date=${d}`}
                  scroll={false}
                  aria-label={full}
                  aria-current={active ? "date" : undefined}
                  className={`flex flex-col items-center rounded-md border py-2 leading-tight ${
                    active
                      ? "border-court bg-court text-white"
                      : "border-line bg-surface hover:border-court"
                  }`}
                >
                  <span className="text-sm">{weekday}</span>
                  <span className="font-display text-2xl font-extrabold">{day}</span>
                  <span className="text-sm">{month}</span>
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>

      <h3 className="mt-6 mb-3 text-2xl font-bold">{chosen.full}</h3>
      {hours.length === 0 || courts.length === 0 ? (
        <Notice>
          {courts.length === 0
            ? "This venue has no courts open right now."
            : data.hours.length === 0
              ? "The venue is closed on this day. Pick another date."
              : "There are no more slots today. Pick another date."}
        </Notice>
      ) : (
        <>
          {!anyFree && (
            <p className="mb-3">No free slots left on this day. Pick another date.</p>
          )}
          {/* The key starts a new choice for each venue and date. */}
          <SlotPicker
            key={`${slug} ${date}`}
            slug={slug}
            date={date}
            dateLabel={chosen.full}
            nextWeekday={nextDay.weekday}
            courts={courts}
            hours={hours}
            initial={replaced ? { courtId: null, hours: [] } : parseChoice(query)}
          />
        </>
      )}
      <p className="mt-3 text-sm text-muted">
        Prices are per court per hour, in Philippine time. Bookings made directly
        with the venue may not show here, so check with the venue before you go.
      </p>
    </>
  );
}

function Notice({ children }: { children: ReactNode }) {
  return <p className="rounded-lg border border-line bg-surface p-6">{children}</p>;
}
