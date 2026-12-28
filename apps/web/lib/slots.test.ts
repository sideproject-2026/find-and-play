import assert from "node:assert/strict";
import { test } from "node:test";
import { joinHours, parseChoice, venueUrl } from "./slots.ts";

test("a choice survives a round trip through the address", () => {
  const url = venueUrl("sample-hub", "2026-12-30", { courtId: 12, hours: [17, 25] });
  assert.equal(url, "/venues/sample-hub?date=2026-12-30&court=12&hours=17,25");
  const query = Object.fromEntries(new URL(url, "http://x").searchParams);
  assert.deepEqual(parseChoice(query), { courtId: 12, hours: [17, 25] });
  assert.equal(venueUrl("a", "2026-12-30", { courtId: null, hours: [] }), "/venues/a?date=2026-12-30");
});

test("values that are not valid are ignored", () => {
  const none = { courtId: null, hours: [] };
  assert.deepEqual(parseChoice({}), none);
  assert.deepEqual(parseChoice({ court: "x", hours: "17" }), none);
  assert.deepEqual(parseChoice({ court: "3", hours: "26,-1,x" }), none);
  assert.deepEqual(parseChoice({ court: "3", hours: "12,9,9,10,11,13" }), {
    courtId: 3,
    hours: [9, 10, 11, 12],
  });
});

test("slots that follow each other are joined", () => {
  assert.deepEqual(joinHours([21, 17, 18]), [
    { start: 17, end: 19 },
    { start: 21, end: 22 },
  ]);
});
