import type { Setting } from "./api.ts";

export type CourtSearch = {
  q: string;
  city: string;
  setting: Setting | "";
  /** Whole pesos per court per hour, or null for any price. */
  maxPrice: number | null;
};

/** The "up to" prices offered as filters. */
export const PRICE_LIMITS = [300, 500, 700];

type RawQuery = Record<string, string | string[] | undefined>;

/** Reads the page's query string. Values that are not valid are ignored. */
export function parseSearch(query: RawQuery): CourtSearch {
  const setting = first(query.setting);
  const maxPrice = first(query.maxPrice);
  return {
    q: first(query.q).trim().slice(0, 100),
    city: first(query.city),
    setting: setting === "indoor" || setting === "outdoor" ? setting : "",
    maxPrice: /^[1-9]\d{0,4}$/.test(maxPrice) ? Number(maxPrice) : null,
  };
}

/** A link to the results for a search. Empty values are left out. */
export function courtsUrl(search: Partial<CourtSearch>, page = 1): string {
  const params = new URLSearchParams({
    ...(search.q && { q: search.q }),
    ...(search.city && { city: search.city }),
    ...(search.setting && { setting: search.setting }),
    ...(search.maxPrice && { maxPrice: String(search.maxPrice) }),
    ...(page > 1 && { page: String(page) }),
  });
  return params.size > 0 ? `/courts?${params}` : "/courts";
}

export function first(value: string | string[] | undefined): string {
  return (Array.isArray(value) ? value[0] : value) ?? "";
}
