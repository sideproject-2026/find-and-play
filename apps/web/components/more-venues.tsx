import Link from "next/link";
import { searchVenues, type VenueSummary } from "@/lib/api";
import { capitalize, formatPriceRange } from "@/lib/format";
import { TOP_COUNT } from "./top-courts";
import { VenuePhoto } from "./venue-photo";

const SHOWN = 5;

/** The venues that follow the top list. The first card is wider than the rest. */
export async function MoreVenues() {
  const { items } = await searchVenues({
    city: "",
    q: "",
    page: 1,
    pageSize: TOP_COUNT + SHOWN,
    sort: "courts",
  });
  // With a short list, repeat the top venues rather than show an empty section.
  const venues = items.length > TOP_COUNT ? items.slice(TOP_COUNT) : items;
  if (venues.length === 0) {
    return <p className="text-muted">No venues are listed yet.</p>;
  }
  return (
    <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {venues.map((venue, i) => (
        <li key={venue.slug} className={i === 0 ? "sm:col-span-2" : undefined}>
          <PlaceCard venue={venue} />
        </li>
      ))}
    </ul>
  );
}

function PlaceCard({ venue }: { venue: VenueSummary }) {
  const count = `${venue.courtsCount} ${venue.courtsCount === 1 ? "court" : "courts"}`;
  return (
    <Link
      href={`/venues/${venue.slug}`}
      className="group flex h-full flex-col overflow-hidden rounded-lg bg-surface ring-1 ring-line hover:ring-2 hover:ring-court"
    >
      <VenuePhoto venue={venue} />
      <div className="flex flex-1 flex-col p-5">
        <h3 className="text-2xl leading-tight font-bold group-hover:underline">{venue.name}</h3>
        <p className="text-muted">
          {[venue.barangay, venue.city].filter(Boolean).join(", ")}
        </p>
        <p className="mt-auto flex flex-wrap justify-between gap-x-4 pt-4">
          <span>
            {[count, ...(venue.settings.length ? [venue.settings.join(" and ")] : [])].join(", ")}
          </span>
          <span className="font-semibold">
            {capitalize(formatPriceRange(venue.minPricePhp, venue.maxPricePhp))}
          </span>
        </p>
      </div>
    </Link>
  );
}
