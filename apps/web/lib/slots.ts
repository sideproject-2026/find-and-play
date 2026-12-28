import { first } from "./search.ts";

/** The slots a player is choosing: one court on one date (BR-06). */
export type SlotChoice = { courtId: number | null; hours: number[] };

export const MAX_SLOTS = 4;

/** Reads the choice kept in the page's address. Values that are not valid are ignored. */
export function parseChoice(query: Record<string, string | string[] | undefined>): SlotChoice {
  const courtId = first(query.court);
  const hours = first(query.hours)
    .split(",")
    .filter((h) => /^\d{1,2}$/.test(h) && Number(h) <= 25)
    .map(Number);
  if (!/^[1-9]\d{0,14}$/.test(courtId) || hours.length === 0) return { courtId: null, hours: [] };
  return {
    courtId: Number(courtId),
    hours: [...new Set(hours)].sort((a, b) => a - b).slice(0, MAX_SLOTS),
  };
}

/** The venue page with a date and a choice, so the choice survives signing in (AC-07). */
export function venueUrl(slug: string, date: string, choice: SlotChoice): string {
  const path = `/venues/${encodeURIComponent(slug)}?date=${encodeURIComponent(date)}`;
  return choice.courtId === null || choice.hours.length === 0
    ? path
    : `${path}&court=${choice.courtId}&hours=${choice.hours.join(",")}`;
}

/** Joins slots that follow each other: 17, 18 and 21 are 17 to 19 and 21 to 22. */
export function joinHours(hours: number[]): { start: number; end: number }[] {
  const ranges: { start: number; end: number }[] = [];
  for (const hour of [...hours].sort((a, b) => a - b)) {
    const last = ranges.at(-1);
    if (last?.end === hour) last.end = hour + 1;
    else ranges.push({ start: hour, end: hour + 1 });
  }
  return ranges;
}
