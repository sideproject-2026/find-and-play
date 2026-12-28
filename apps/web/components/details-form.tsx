"use client";

import { useActionState } from "react";
import { type SaveState, saveDetails } from "@/app/account/actions";

const INPUT = "mt-1 min-h-12 w-full rounded-md border border-line bg-surface px-4 text-ink";

export function DetailsForm({
  email,
  name,
  mobileNumber,
}: {
  email: string;
  name: string;
  mobileNumber: string;
}) {
  const [state, save, saving] = useActionState<SaveState, FormData>(saveDetails, {
    result: "none",
    message: "",
    name,
    mobileNumber,
  });
  return (
    <form action={save} className="space-y-4">
      <div>
        <p className="font-semibold">Email</p>
        <p className="break-words">{email}</p>
      </div>
      <div>
        <label htmlFor="name" className="font-semibold">
          Name
        </label>
        <input
          id="name"
          name="name"
          autoComplete="name"
          required
          maxLength={100}
          defaultValue={state.name}
          className={INPUT}
        />
      </div>
      <div>
        <label htmlFor="mobileNumber" className="font-semibold">
          Mobile number
        </label>
        <input
          id="mobileNumber"
          name="mobileNumber"
          type="tel"
          autoComplete="tel"
          required
          maxLength={20}
          placeholder="0917 123 4567"
          defaultValue={state.mobileNumber}
          className={`${INPUT} placeholder:text-muted`}
        />
      </div>
      <button
        type="submit"
        disabled={saving}
        className="min-h-12 cursor-pointer rounded-md bg-accent px-6 font-semibold text-accent-ink disabled:opacity-60"
      >
        {saving ? "Saving…" : "Save details"}
      </button>
      <p role="status" className={state.result === "failed" ? "font-semibold text-now" : "text-outdoor"}>
        {saving ? "" : state.message}
      </p>
    </form>
  );
}
