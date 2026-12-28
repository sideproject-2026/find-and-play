"use server";

import { auth } from "@clerk/nextjs/server";
import { redirect } from "next/navigation";
import { createHold, getActiveHold } from "@/lib/api";
import { SIGN_IN_URL } from "@/lib/auth-urls";
import { venueUrl } from "@/lib/slots";

export type HoldProblem = { message: string; holdReference?: string };

/** Holds the slots and opens the booking. Returns only when that is not possible. */
export async function holdSlots(
  venueSlug: string,
  date: string,
  courtId: number,
  hours: number[],
): Promise<HoldProblem> {
  const token = await (await auth()).getToken();
  if (!token) {
    const back = venueUrl(venueSlug, date, { courtId, hours });
    redirect(`${SIGN_IN_URL}?${new URLSearchParams({ redirect_url: back })}`);
  }
  let reference: string;
  try {
    const result = await createHold(token, { venueSlug, date, courtId, hours });
    if (!result.ok) {
      const held = result.code === "hold_exists" ? await getActiveHold(token) : null;
      return { message: result.message, holdReference: held?.reference };
    }
    reference = result.booking.reference;
  } catch (err) {
    console.error(err);
    return { message: "Something went wrong. Please try again." };
  }
  redirect(`/bookings/${reference}`);
}
