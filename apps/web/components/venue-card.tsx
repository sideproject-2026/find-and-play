import Link from "next/link";
import type { VenueSummary } from "@/lib/api";
import { capitalize, formatPriceRange } from "@/lib/format";
import { VenuePhoto } from "./venue-photo";

export function VenueCard({ venue }: { venue: VenueSummary }) {
  const courts = `${venue.courtsCount} ${venue.courtsCount === 1 ? "court" : "courts"}`;
  return (
    <Link
      href={`/venues/${venue.slug}`}
      className="flex h-full flex-col overflow-hidden rounded-lg border border-line bg-surface hover:border-court"
    >
      <VenuePhoto venue={venue} />
      <div className="flex flex-1 flex-col p-5">
        <h2 className="text-2xl leading-tight font-bold">{venue.name}</h2>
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
      </div>
    </Link>
  );
}
