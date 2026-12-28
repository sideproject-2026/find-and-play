import { cache } from "react";

// These types mirror the JSON in apps/api/internal/venues/model.go.
export type City = { slug: string; name: string; venueCount: number };
export type Setting = "indoor" | "outdoor";

export type Photo = {
  key: string;
  width: number;
  height: number;
  /** Describes the photo, so it is also the alt text. */
  caption: string;
  credit: string;
  sourceUrl: string;
};

export type VenueSummary = {
  slug: string;
  name: string;
  city: string;
  barangay: string;
  courtsCount: number;
  settings: Setting[];
  minPricePhp: number | null;
  maxPricePhp: number | null;
  coverPhoto: Photo | null;
};

export type SearchResult = {
  items: VenueSummary[];
  total: number;
  page: number;
  pageSize: number;
};

export type Rate = {
  band: "off_peak" | "peak";
  daysMask: number;
  startHour: number;
  endHour: number;
  pricePhp: number;
};

export type VenueProfile = {
  slug: string;
  name: string;
  description: string;
  addressLine: string;
  barangay: string;
  postalCode: string;
  city: string;
  citySlug: string;
  latitude: number;
  longitude: number;
  courts: {
    name: string;
    setting: Setting;
    surface: "concrete" | "sports_tile" | "wood" | "other";
    hasLights: boolean;
    notes: string;
  }[];
  hours: {
    dayOfWeek: number;
    isClosed: boolean;
    openHour: number | null;
    closeHour: number | null;
  }[];
  rates: Rate[];
  amenities: { code: string; label: string }[];
  channels: {
    kind: "messenger" | "phone" | "website" | "viber" | "instagram";
    value: string;
    label: string;
  }[];
  photos: Photo[];
};

/** Photos are served from public/photos until photo storage is chosen. */
export function photoUrl(photo: Photo): string {
  return `/photos/${photo.key}`;
}

export type SlotStatus = "free" | "past" | "unavailable";

export type Availability = {
  date: string;
  firstDate: string;
  lastDate: string;
  /** Empty when the venue is closed that day. */
  hours: { hour: number; band: Rate["band"] | null; pricePhp: number | null }[];
  /** `slots` has one status for each entry in `hours`, in the same order. */
  courts: { name: string; setting: Setting; slots: SlotStatus[] }[];
};

/** The signed-in player, from apps/api/internal/players/model.go. */
export type Player = { name: string; email: string; mobileNumber: string };

const API_URL = process.env.API_URL ?? "http://localhost:8080";

/** Returns null on 404, or another status in `missing`, and throws on any other failure. */
async function get<T>(path: string, missing = [404]): Promise<T | null> {
  const res = await fetch(`${API_URL}${path}`, {
    signal: AbortSignal.timeout(10_000),
  });
  if (missing.includes(res.status)) return null;
  if (!res.ok) throw new Error(`API ${path} returned ${res.status}`);
  return res.json() as Promise<T>;
}

export const getCities = cache(async () => {
  const res = await get<{ items: City[] }>("/v1/cities");
  return res?.items ?? [];
});

export async function searchVenues(params: {
  city: string;
  q: string;
  page: number;
  /** Venues with at least one court of this kind. */
  setting?: Setting | "";
  /** Venues with a current rate at or below this many pesos. */
  maxPrice?: number | null;
  pageSize?: number;
  /** "courts" puts the venues with the most courts first. */
  sort?: "name" | "courts";
}): Promise<SearchResult> {
  const query = new URLSearchParams({
    city: params.city,
    q: params.q,
    page: String(params.page),
    ...(params.setting && { setting: params.setting }),
    ...(params.maxPrice && { maxPrice: String(params.maxPrice) }),
    ...(params.pageSize && { pageSize: String(params.pageSize) }),
    ...(params.sort && { sort: params.sort }),
  });
  const res = await get<SearchResult>(`/v1/venues?${query}`);
  if (!res) throw new Error("API has no venue search");
  return res;
}

export const getVenue = cache((slug: string) =>
  get<VenueProfile>(`/v1/venues/${encodeURIComponent(slug)}`),
);

/** Today when no date is given. Null when the venue or the date cannot be shown. */
export function getAvailability(slug: string, date?: string) {
  const query = date ? `?date=${encodeURIComponent(date)}` : "";
  return get<Availability>(
    `/v1/venues/${encodeURIComponent(slug)}/availability${query}`,
    [400, 404],
  );
}

function callMe(token: string, init?: RequestInit) {
  return fetch(`${API_URL}/v1/me`, {
    ...init,
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
    signal: AbortSignal.timeout(15_000),
  });
}

/** `token` is the caller's Clerk session token. Null when the API refuses it. */
export async function getMe(token: string): Promise<Player | null> {
  const res = await callMe(token);
  if (res.status === 401) return null;
  if (!res.ok) throw new Error(`API GET /v1/me returned ${res.status}`);
  return res.json() as Promise<Player>;
}

/** Returns null when saved, or what the player has to correct. */
export async function updateMe(
  token: string,
  details: Pick<Player, "name" | "mobileNumber">,
): Promise<string | null> {
  const res = await callMe(token, { method: "PUT", body: JSON.stringify(details) });
  if (res.ok) return null;
  if (res.status === 400) {
    const body = (await res.json()) as { error: { message: string } };
    return body.error.message;
  }
  throw new Error(`API PUT /v1/me returned ${res.status}`);
}

export async function deleteMe(token: string): Promise<void> {
  const res = await callMe(token, { method: "DELETE" });
  if (!res.ok) throw new Error(`API DELETE /v1/me returned ${res.status}`);
}
