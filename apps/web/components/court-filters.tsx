import type { ReactNode } from "react";
import { formatPeso } from "@/lib/format";
import { type CourtSearch, courtsUrl, PRICE_LIMITS } from "@/lib/search";
import { Chip } from "./chip";
import { CityChips } from "./city-chips";

const SETTINGS = [
  { value: "", label: "Any" },
  { value: "indoor", label: "Indoor" },
  { value: "outdoor", label: "Outdoor" },
] as const;

/** Filters as links, so each result list has its own address and needs no script. */
export function CourtFilters({ search }: { search: CourtSearch }) {
  return (
    <div className="mt-6 mb-10 flex flex-wrap gap-x-12 gap-y-6">
      <Group id="filter-city" label="City" wide>
        <CityChips search={search} />
      </Group>
      <Group id="filter-setting" label="Court type">
        <ul className="flex flex-wrap gap-2">
          {SETTINGS.map(({ value, label }) => (
            <li key={value}>
              <Chip
                href={courtsUrl({ ...search, setting: value })}
                active={search.setting === value}
              >
                {label}
              </Chip>
            </li>
          ))}
        </ul>
      </Group>
      <Group id="filter-price" label="Price per court per hour">
        <ul className="flex flex-wrap gap-2">
          {[null, ...PRICE_LIMITS].map((limit) => (
            <li key={limit ?? "any"}>
              <Chip
                href={courtsUrl({ ...search, maxPrice: limit })}
                active={search.maxPrice === limit}
              >
                {limit === null ? "Any" : `Up to ${formatPeso(limit)}`}
              </Chip>
            </li>
          ))}
        </ul>
      </Group>
    </div>
  );
}

function Group({
  id,
  label,
  wide,
  children,
}: {
  id: string;
  label: string;
  wide?: boolean;
  children: ReactNode;
}) {
  return (
    <div role="group" aria-labelledby={id} className={wide ? "w-full" : undefined}>
      <p id={id} className="mb-2 font-semibold">
        {label}
      </p>
      {children}
    </div>
  );
}
