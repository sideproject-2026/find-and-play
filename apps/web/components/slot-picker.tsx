"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, useTransition } from "react";
import { holdSlots, type HoldProblem } from "@/app/venues/[slug]/actions";
import type { Availability } from "@/lib/api";
import { formatHour, formatHours, formatPeso } from "@/lib/format";
import { joinHours, MAX_SLOTS, type SlotChoice, venueUrl } from "@/lib/slots";

/** Slots shown may be at most 5 seconds old. */
const REFRESH_MS = 5000;

export type SlotRow = Availability["hours"][number] & {
  slots: Availability["courts"][number]["slots"];
};

export function SlotPicker({
  slug,
  date,
  dateLabel,
  nextWeekday,
  courts,
  hours,
  initial,
}: {
  slug: string;
  date: string;
  dateLabel: string;
  nextWeekday: string;
  courts: Availability["courts"];
  hours: SlotRow[];
  initial: SlotChoice;
}) {
  const router = useRouter();
  const [choice, setChoice] = useState(initial);
  const [problem, setProblem] = useState<HoldProblem | null>(null);
  const [holding, startHolding] = useTransition();

  useEffect(() => {
    const timer = setInterval(() => {
      if (document.visibilityState === "visible" && !holding) router.refresh();
    }, REFRESH_MS);
    return () => clearInterval(timer);
  }, [router, holding]);

  // Someone else can take a chosen slot, so only the free ones still count.
  const row = courts.findIndex((c) => c.id === choice.courtId);
  const chosen = hours.filter(
    (h) => choice.hours.includes(h.hour) && h.slots[row] === "free" && h.pricePhp !== null,
  );
  const lost = choice.hours.length - chosen.length;
  const total = chosen.reduce((sum, h) => sum + (h.pricePhp ?? 0), 0);

  function choose(next: SlotChoice) {
    setChoice(next);
    // Keeps the choice in the address, so it is still there after signing in.
    window.history.replaceState(null, "", venueUrl(slug, date, next));
  }

  function toggle(courtId: number, hour: number) {
    setProblem(null);
    if (courtId !== choice.courtId) {
      choose({ courtId, hours: [hour] });
      return;
    }
    const current = chosen.map((h) => h.hour);
    if (current.includes(hour)) {
      choose({ courtId, hours: current.filter((h) => h !== hour) });
    } else if (current.length === MAX_SLOTS) {
      setProblem({ message: `Up to ${MAX_SLOTS} hours per booking.` });
    } else {
      choose({ courtId, hours: [...current, hour].sort((a, b) => a - b) });
    }
  }

  function hold() {
    const { courtId } = choice;
    if (courtId === null) return;
    setProblem(null);
    startHolding(async () => {
      setProblem(await holdSlots(slug, date, courtId, chosen.map((h) => h.hour)));
      router.refresh();
    });
  }

  return (
    <>
      <div
        role="region"
        aria-label={`Slots on ${dateLabel}`}
        tabIndex={0}
        className="relative overflow-x-auto rounded-lg border border-line bg-surface"
      >
        <table className="w-full border-separate border-spacing-1 text-sm">
          <thead>
            <tr>
              <th scope="col" className="sticky left-0 z-10 bg-surface px-3 text-left">
                Court
              </th>
              {hours.map(({ hour }) => (
                <th
                  key={hour}
                  scope="col"
                  className="min-w-14 py-2 align-bottom font-normal whitespace-nowrap text-muted"
                >
                  {/* Hours after midnight fall on the next calendar day. */}
                  {hour >= 24 && <span className="block">{nextWeekday}</span>}
                  {formatHour(hour)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {courts.map((court, i) => (
              <tr key={court.id}>
                <th scope="row" className="sticky left-0 z-10 bg-surface px-3 text-left whitespace-nowrap">
                  <span className="block text-base font-semibold">{court.name}</span>
                  <span className="font-normal text-muted">{court.setting}</span>
                </th>
                {hours.map(({ hour, pricePhp, slots }) => {
                  if (slots[i] !== "free" || pricePhp === null) {
                    return (
                      <td key={hour} className="h-14 rounded-sm bg-line">
                        <span className="sr-only">Unavailable</span>
                      </td>
                    );
                  }
                  const picked = court.id === choice.courtId && choice.hours.includes(hour);
                  return (
                    <td key={hour} className="h-14 p-0">
                      <button
                        type="button"
                        aria-pressed={picked}
                        aria-label={`${court.name}, ${formatHour(hour)}, ${formatPeso(pricePhp)}`}
                        onClick={() => toggle(court.id, hour)}
                        disabled={holding}
                        className={`h-14 w-full cursor-pointer rounded-sm border font-semibold ${
                          picked
                            ? "border-court bg-court text-white"
                            : "border-court bg-surface hover:bg-court/10"
                        }`}
                      >
                        {formatPeso(pricePhp)}
                      </button>
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <ul className="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-sm">
        {[
          ["Free", "border border-court bg-surface"],
          ["Your choice", "bg-court"],
          ["Unavailable", "bg-line"],
        ].map(([label, style]) => (
          <li key={label} className="flex items-center gap-2">
            <span aria-hidden="true" className={`h-4 w-4 rounded-sm ${style}`} />
            {label}
          </li>
        ))}
      </ul>

      <div className="sticky bottom-0 z-20 mt-4 rounded-lg border-2 border-court bg-surface p-4">
        <div className="flex flex-wrap items-center gap-x-6 gap-y-3">
          <div className="mr-auto" aria-live="polite">
            {chosen.length === 0 ? (
              <p className="font-semibold">Pick a time slot</p>
            ) : (
              <>
                <p className="font-semibold">
                  {courts[row].name},{" "}
                  {joinHours(chosen.map((h) => h.hour))
                    .map((r) => formatHours(r.start, r.end))
                    .join(" and ")}
                </p>
                <p>
                  <span className="text-2xl font-bold">{formatPeso(total)}</span>{" "}
                  <span className="text-muted">
                    for {chosen.length} {chosen.length === 1 ? "hour" : "hours"}
                  </span>
                </p>
              </>
            )}
          </div>
          <button
            type="button"
            onClick={hold}
            disabled={holding || chosen.length === 0}
            className="min-h-12 cursor-pointer rounded-md bg-accent px-6 font-semibold text-accent-ink disabled:cursor-not-allowed disabled:opacity-60"
          >
            {holding ? "Holding…" : "Hold for 10 minutes"}
          </button>
        </div>
        <div role="alert" className="font-semibold text-now">
          {lost > 0 && !problem && (
            <p className="mt-2">
              {lost === 1 ? "A slot you picked is" : "Slots you picked are"} no longer free.
            </p>
          )}
          {problem && (
            <p className="mt-2">
              {problem.message}{" "}
              {problem.holdReference && (
                <Link href={`/bookings/${problem.holdReference}`} className="text-ink underline">
                  See the slots you are holding
                </Link>
              )}
            </p>
          )}
        </div>
      </div>
    </>
  );
}
