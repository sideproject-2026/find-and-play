import type { Rate, VenueProfile } from "./api.ts";

export type Block = {
  start: number;
  end: number;
  /** Null when no rate covers these hours. */
  band: Rate["band"] | null;
  pricePhp: number | null;
};

/** The weekday (0 is Sunday) and the hour, with minutes as a fraction, in Manila. */
export function manilaTime(now: Date): { day: number; hour: number } {
  // The Philippines is UTC+8 all year.
  const local = new Date(now.getTime() + 8 * 60 * 60 * 1000);
  return {
    day: local.getUTCDay(),
    hour: local.getUTCHours() + local.getUTCMinutes() / 60,
  };
}

/** Splits a venue's open hours on one weekday into blocks with the same rate. */
export function dayBlocks(
  venue: Pick<VenueProfile, "hours" | "rates">,
  day: number,
): Block[] {
  const hours = venue.hours.find((h) => h.dayOfWeek === day);
  if (!hours || hours.isClosed || hours.openHour === null || hours.closeHour === null) {
    return [];
  }
  const blocks: Block[] = [];
  for (let hour = hours.openHour; hour < hours.closeHour; hour++) {
    const matches = venue.rates.filter(
      (r) => r.daysMask & (1 << day) && r.startHour <= hour && hour < r.endHour,
    );
    // Peak wins where bands overlap.
    const rate = matches.find((r) => r.band === "peak") ?? matches[0];
    const band = rate?.band ?? null;
    const pricePhp = rate?.pricePhp ?? null;
    const last = blocks.at(-1);
    if (last && last.band === band && last.pricePhp === pricePhp) {
      last.end = hour + 1;
    } else {
      blocks.push({ start: hour, end: hour + 1, band, pricePhp });
    }
  }
  return blocks;
}
