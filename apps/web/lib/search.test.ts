import assert from "node:assert/strict";
import { test } from "node:test";
import { courtsUrl, parseSearch } from "./search.ts";

test("a search survives a round trip through its link", () => {
  const search = { q: "Pasig", city: "pasig", setting: "indoor", maxPrice: 500 } as const;
  const query = new URL(courtsUrl(search), "http://localhost").searchParams;
  assert.deepEqual(parseSearch(Object.fromEntries(query)), search);
});

test("values that are not valid are ignored", () => {
  assert.deepEqual(parseSearch({ setting: "roof", maxPrice: "-5", q: ["  a ", "b"] }), {
    q: "a", city: "", setting: "", maxPrice: null,
  });
  assert.equal(parseSearch({ maxPrice: "0" }).maxPrice, null);
});

test("empty values and page 1 are left out of the link", () => {
  assert.equal(courtsUrl({ q: "", city: "", setting: "", maxPrice: null }), "/courts");
  assert.equal(courtsUrl({ setting: "outdoor" }, 2), "/courts?setting=outdoor&page=2");
});
