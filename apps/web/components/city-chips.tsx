import Link from "next/link";
import { getCities } from "@/lib/api";

/** Cities that have at least one listed venue. */
export async function CityChips({ selected }: { selected?: string }) {
  const cities = (await getCities()).filter((c) => c.venueCount > 0);
  return (
    <ul className="flex flex-wrap gap-2">
      {cities.map((city) => {
        const active = city.slug === selected;
        return (
          <li key={city.slug}>
            <Link
              href={`/courts?city=${city.slug}`}
              aria-current={active ? "true" : undefined}
              className={`inline-flex min-h-11 items-center gap-2 rounded-full border px-4 ${
                active
                  ? "border-court bg-court text-white"
                  : "border-line bg-surface hover:border-court"
              }`}
            >
              {city.name}
              <span className={active ? "text-white" : "text-muted"}>
                {city.venueCount}
              </span>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
