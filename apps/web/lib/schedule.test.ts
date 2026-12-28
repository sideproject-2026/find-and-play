import assert from "node:assert/strict";
import { test } from "node:test";
import { dayBlocks, manilaTime } from "./schedule.ts";

const hours = [
  { dayOfWeek: 0, isClosed: true, openHour: null, closeHour: null },
  { dayOfWeek: 1, isClosed: false, openHour: 8, closeHour: 26 },
];
const offPeak = { band: "off_peak" as const, daysMask: 127, startHour: 8, endHour: 26, pricePhp: 600 };
const peak = { band: "peak" as const, daysMask: 127, startHour: 17, endHour: 24, pricePhp: 950 };

test("peak wins over off-peak, and hours run past midnight", () => {
  assert.deepEqual(dayBlocks({ hours, rates: [offPeak, peak] }, 1), [
    { start: 8, end: 17, band: "off_peak", pricePhp: 600 },
    { start: 17, end: 24, band: "peak", pricePhp: 950 },
    { start: 24, end: 26, band: "off_peak", pricePhp: 600 },
  ]);
});

test("a closed day has no blocks", () => {
  assert.deepEqual(dayBlocks({ hours, rates: [offPeak] }, 0), []);
});

test("rates for other days are ignored", () => {
  const sundayOnly = { ...offPeak, daysMask: 1 };
  assert.deepEqual(dayBlocks({ hours, rates: [sundayOnly] }, 1), [
    { start: 8, end: 26, band: null, pricePhp: null },
  ]);
});

test("Manila is already on the next day in the UTC evening", () => {
  // Sunday 4:30 PM UTC is Monday 12:30 AM in Manila.
  assert.deepEqual(manilaTime(new Date("2026-01-04T16:30:00Z")), { day: 1, hour: 0.5 });
});
