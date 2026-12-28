import assert from "node:assert/strict";
import { test } from "node:test";
import { addDays, dateParts, datesBetween, isDate } from "./dates.ts";

test("dates cross month and year ends", () => {
  assert.equal(addDays("2026-12-31", 1), "2027-01-01");
  assert.deepEqual(datesBetween("2026-02-27", "2026-03-01"), [
    "2026-02-27", "2026-02-28", "2026-03-01",
  ]);
});

test("only YYYY-MM-DD is a date", () => {
  assert.equal(isDate("2026-12-28"), true);
  assert.equal(isDate("2026-13-01"), false);
  assert.equal(isDate("tomorrow"), false);
  assert.equal(isDate(""), false);
});

test("the weekday does not depend on the local time zone", () => {
  const { weekday, day, month } = dateParts("2026-12-28");
  assert.deepEqual([weekday, day, month], ["Mon", "28", "Dec"]);
});
