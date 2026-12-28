import assert from "node:assert/strict";
import { test } from "node:test";
import { formatDays, formatHour, formatMobile, formatPriceRange } from "./format.ts";

test("hours use MN and NN, and wrap past midnight", () => {
  assert.deepEqual([0, 6, 12, 17, 24, 26].map(formatHour), [
    "12 MN", "6 AM", "12 NN", "5 PM", "12 MN", "2 AM",
  ]);
});

test("price range", () => {
  assert.equal(formatPriceRange(500, 1200), "₱500 to ₱1,200");
  assert.equal(formatPriceRange(500, 500), "₱500");
  assert.equal(formatPriceRange(null, null), "Ask venue for rates");
});

test("days mask starts on Sunday", () => {
  assert.equal(formatDays(127), "Every day");
  assert.equal(formatDays(0b1000001), "Sun, Sat");
});

test("mobile numbers are shown the local way", () => {
  assert.equal(formatMobile("+639171234567"), "0917 123 4567");
  assert.equal(formatMobile(""), "");
});
