import type { Metadata } from "next";
import { auth } from "@clerk/nextjs/server";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { BookingView } from "@/components/booking-view";
import { getBooking, getMe } from "@/lib/api";

type Props = PageProps<"/bookings/[reference]">;

export const metadata: Metadata = { title: "Your booking", robots: { index: false } };

export default function BookingPage({ params }: Props) {
  return (
    <div className="mx-auto max-w-5xl px-4 py-8 sm:py-12">
      <Suspense fallback={<p className="text-muted">Loading your booking…</p>}>
        <BookingDetails params={params} />
      </Suspense>
    </div>
  );
}

async function BookingDetails({ params }: Pick<Props, "params">) {
  const { reference } = await params;
  const { getToken, redirectToSignIn } = await auth();
  const token = await getToken();
  if (!token) return redirectToSignIn({ returnBackUrl: `/bookings/${encodeURIComponent(reference)}` });
  const booking = await getBooking(token, reference);
  if (!booking) notFound();

  // Only a hold asks for the player's details.
  const player = booking.status === "held" ? await getMe(token) : null;
  return <BookingView booking={booking} player={player} />;
}
