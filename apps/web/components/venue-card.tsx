import Link from "next/link";
import type { VenueSummary } from "@/lib/api";
import { capitalize, formatPriceRange } from "@/lib/format";

export function VenueCard({ venue }: { venue: VenueSummary }) {
  const courts = `${venue.courtsCount} ${venue.courtsCount === 1 ? "court" : "courts"}`;
  return (
    <Link
      href={`/venues/${venue.slug}`}
      className="flex h-full flex-col rounded-lg border border-line bg-surface p-5 hover:border-court"
    >
      <h2 className="text-lg font-semibold">{venue.name}</h2>
      <p className="text-muted">
        {[venue.barangay, venue.city].filter(Boolean).join(", ")}
      </p>
      <p className="mt-3">
        {courts}
        {venue.settings.length > 0 &&
          `, ${venue.settings.join(" and ")}`}
      </p>
      <p className="mt-auto pt-3 font-semibold">
        {capitalize(formatPriceRange(venue.minPricePhp, venue.maxPricePhp))}
        {venue.minPricePhp !== null && (
          <span className="font-normal text-muted"> per court per hour</span>
        )}
      </p>
    </Link>
  );
}
