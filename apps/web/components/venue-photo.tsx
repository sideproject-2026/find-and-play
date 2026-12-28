import Image from "next/image";
import { photoUrl, type VenueSummary } from "@/lib/api";

/**
 * The venue's cover photo for a card, or a drawing of its courts when it has
 * none. The photo's credit is on the venue page that the card links to.
 */
export function VenuePhoto({ venue }: { venue: VenueSummary }) {
  if (!venue.coverPhoto) return <CourtPlan venue={venue} />;
  return (
    <div className="relative h-48 bg-line">
      <Image
        src={photoUrl(venue.coverPhoto)}
        alt={venue.coverPhoto.caption}
        fill
        sizes="(min-width: 640px) 640px, 100vw"
        className="object-cover"
      />
    </div>
  );
}

/** One small court from above for each court at the venue. */
function CourtPlan({ venue }: { venue: VenueSummary }) {
  const indoor = venue.settings.includes("indoor");
  const outdoor = venue.settings.includes("outdoor");
  const ground =
    indoor && outdoor
      ? "bg-[linear-gradient(115deg,var(--court)_50%,var(--outdoor)_50%)]"
      : outdoor
        ? "bg-outdoor"
        : "bg-court";
  return (
    <div
      aria-hidden="true"
      className={`flex h-48 items-center justify-center gap-3 px-5 ${ground}`}
    >
      {Array.from({ length: Math.min(venue.courtsCount, 6) }, (_, i) => (
        <svg
          key={i}
          viewBox="0 0 44 92"
          className="h-24 min-w-0"
          fill="none"
          stroke="white"
          strokeOpacity="0.8"
          strokeWidth="1.5"
        >
          <path d="M2 2H42V90H2ZM2 31H42M2 61H42M22 2V31M22 61V90" />
          <path d="M0 46H44" strokeDasharray="2 2" />
        </svg>
      ))}
    </div>
  );
}
