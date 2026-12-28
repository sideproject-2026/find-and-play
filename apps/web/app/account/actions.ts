"use server";

import { auth } from "@clerk/nextjs/server";
import { deleteMe, updateMe } from "@/lib/api";

export type SaveState = {
  result: "none" | "saved" | "failed";
  message: string;
  name: string;
  mobileNumber: string;
};

const SIGNED_OUT = "You are signed out. Sign in again to continue.";
const TRY_AGAIN = "Something went wrong. Please try again.";

export async function saveDetails(_: SaveState, form: FormData): Promise<SaveState> {
  const details = {
    name: String(form.get("name") ?? ""),
    mobileNumber: String(form.get("mobileNumber") ?? ""),
  };
  const token = await (await auth()).getToken();
  if (!token) return { result: "failed", message: SIGNED_OUT, ...details };
  try {
    const problem = await updateMe(token, details);
    return problem
      ? { result: "failed", message: problem, ...details }
      : { result: "saved", message: "Your details are saved.", ...details };
  } catch (err) {
    console.error(err);
    return { result: "failed", message: TRY_AGAIN, ...details };
  }
}

/** Returns an error message, or null when the account is gone. */
export async function deleteAccount(): Promise<string | null> {
  const token = await (await auth()).getToken();
  if (!token) return SIGNED_OUT;
  try {
    await deleteMe(token);
    return null;
  } catch (err) {
    console.error(err);
    return TRY_AGAIN;
  }
}
