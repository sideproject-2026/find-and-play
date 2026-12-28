import Link from "next/link";
import { HoldPanel } from "@/components/hold-panel";
import type { Booking, Player } from "@/lib/api";
import { dateParts } from "@/lib/dates";
import { formatHours, formatMobile, formatPeso } from "@/lib/format";
import { venueUrl } from "@/lib/slots";

/** A hold to confirm, a confirmed booking, or a hold that has ended. */
export function BookingView({ booking, player }: { booking: Booking; player: Player | null }) {
  if (booking.status === "confirmed") {
    return (
      <>
        <h1 className="text-5xl font-extrabold">Your court is booked</h1>
        <p className="mt-4">Booking reference</p>
        <p className="font-display text-4xl font-extrabold tracking-wide">{booking.reference}</p>
        <Summary booking={booking} />
        <p className="mt-6 max-w-prose rounded-md border-2 border-accent bg-surface p-4">
          <span className="font-semibold">
            Pay {formatPeso(booking.totalPhp)} to the venue directly.
          </span>{" "}
          Find and Play does not collect payment. Show your booking reference when you arrive.
        </p>
        <Link
          href={`/venues/${booking.venueSlug}`}
          className="mt-4 inline-flex min-h-11 items-center font-semibold underline"
        >
          Venue details and contacts
        </Link>
      </>
    );
  }
  if (booking.status === "held") {
    return (
      <>
        <h1 className="text-5xl font-extrabold">Check and confirm</h1>
        <Summary booking={booking} />
        <HoldPanel
          reference={booking.reference}
          secondsLeft={booking.secondsLeft}
          name={player?.name ?? ""}
          mobileNumber={formatMobile(player?.mobileNumber ?? "")}
        />
      </>
    );
  }
  return (
    <>
      <h1 className="text-5xl font-extrabold">
        {booking.status === "released" ? "Slots released" : "Your hold expired"}
      </h1>
      <p className="mt-4 max-w-prose">
        {booking.status === "released"
          ? "Other players can book these slots now."
          : "Slots are kept for 10 minutes. These were not confirmed in time, so other players can book them now."}
      </p>
      <Summary booking={booking} />
      <Link
        href={venueUrl(booking.venueSlug, booking.date, {
          courtId: booking.courtId,
          hours: booking.slots.map((s) => s.hour),
        })}
        className="mt-6 inline-flex min-h-12 items-center rounded-md bg-accent px-6 font-semibold text-accent-ink"
      >
        Pick slots again
      </Link>
    </>
  );
}

function Summary({ booking }: { booking: Booking }) {
  return (
    <section className="mt-6 max-w-xl rounded-lg border border-line bg-surface p-6">
      <h2 className="text-2xl font-bold">{booking.venueName}</h2>
      <p className="text-muted">{booking.address}</p>
      <p className="mt-4 font-semibold">
        {booking.court}, {dateParts(booking.date).full}
      </p>
      <ul className="mt-2 divide-y divide-line border-y border-line">
        {booking.slots.map(({ hour, pricePhp }) => (
          <li key={hour} className="flex justify-between py-2">
            <span>
              {formatHours(hour, hour + 1)}
              {hour >= 24 && <span className="text-muted"> (next day)</span>}
            </span>
            <span>{formatPeso(pricePhp)}</span>
          </li>
        ))}
      </ul>
      <p className="mt-3 flex items-baseline justify-between font-semibold">
        <span>Total</span>
        <span className="text-2xl font-bold">{formatPeso(booking.totalPhp)}</span>
      </p>
      <p className="mt-2 text-sm text-muted">Philippine time.</p>
    </section>
  );
}
