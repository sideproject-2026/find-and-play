"use server";

import { auth } from "@clerk/nextjs/server";
import { refresh } from "next/cache";
import { changeBooking, updateMe } from "@/lib/api";

export type ConfirmState = { message: string; name: string; mobileNumber: string };

const SIGNED_OUT = "You are signed out. Sign in again to continue.";
const TRY_AGAIN = "Something went wrong. Please try again.";

/** Saves the player's details, then confirms the held slots. */
export async function confirmBooking(
  reference: string,
  _: ConfirmState,
  form: FormData,
): Promise<ConfirmState> {
  const details = {
    name: String(form.get("name") ?? ""),
    mobileNumber: String(form.get("mobileNumber") ?? ""),
  };
  const token = await (await auth()).getToken();
  if (!token) return { message: SIGNED_OUT, ...details };
  let message = "";
  try {
    message =
      (await updateMe(token, details)) ??
      (await changeBooking(token, reference, "confirm")) ??
      "";
  } catch (err) {
    console.error(err);
    message = TRY_AGAIN;
  }
  refresh();
  return { message, ...details };
}

/** Returns an error message, or null when the slots are free again. */
export async function releaseHold(reference: string): Promise<string | null> {
  const token = await (await auth()).getToken();
  if (!token) return SIGNED_OUT;
  try {
    const problem = await changeBooking(token, reference, "release");
    refresh();
    return problem;
  } catch (err) {
    console.error(err);
    return TRY_AGAIN;
  }
}
