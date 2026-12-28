import { getCities } from "@/lib/api";
import { type CourtSearch, courtsUrl } from "@/lib/search";
import { Chip } from "./chip";

/**
 * Cities that have at least one listed venue. Given the current search, it marks
 * the selected city and keeps the other filters. Choosing a city drops the typed
 * text, since that may name a different city.
 */
export async function CityChips({ search }: { search?: CourtSearch }) {
  const cities = (await getCities()).filter((c) => c.venueCount > 0);
  return (
    <ul className="flex flex-wrap gap-2">
      {search && (
        <li>
          <Chip href={courtsUrl({ ...search, city: "" })} active={!search.city}>
            All cities
          </Chip>
        </li>
      )}
      {cities.map((city) => {
        const active = city.slug === search?.city;
        return (
          <li key={city.slug}>
            <Chip href={courtsUrl({ ...search, q: "", city: city.slug })} active={active}>
              {city.name}
              {/* The count ignores the other filters, so only the plain list has it. */}
              {!search && <span className="text-muted">{city.venueCount}</span>}
            </Chip>
          </li>
        );
      })}
    </ul>
  );
}
