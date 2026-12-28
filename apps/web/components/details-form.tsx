"use client";

import { useActionState } from "react";
import { type SaveState, saveDetails } from "@/app/account/actions";
import { DetailsFields } from "@/components/details-fields";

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
      <DetailsFields name={state.name} mobileNumber={state.mobileNumber} />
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
