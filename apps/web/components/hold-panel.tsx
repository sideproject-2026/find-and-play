"use client";

import { useRouter } from "next/navigation";
import { useActionState, useEffect, useState, useTransition } from "react";
import {
  confirmBooking,
  type ConfirmState,
  releaseHold,
} from "@/app/bookings/[reference]/actions";
import { DetailsFields } from "@/components/details-fields";

/** The countdown, the player's details and the choice to confirm or release. */
export function HoldPanel({
  reference,
  secondsLeft,
  name,
  mobileNumber,
}: {
  reference: string;
  secondsLeft: number;
  name: string;
  mobileNumber: string;
}) {
  const [state, confirm, confirming] = useActionState<ConfirmState, FormData>(
    confirmBooking.bind(null, reference),
    { message: "", name, mobileNumber },
  );
  const [releaseProblem, setReleaseProblem] = useState("");
  const [releasing, startReleasing] = useTransition();
  const busy = confirming || releasing;

  return (
    <div className="mt-6 max-w-xl">
      <Countdown secondsLeft={secondsLeft} />
      <form action={confirm} className="mt-6 space-y-4">
        <p className="text-muted">The venue sees your name and mobile number with this booking.</p>
        <DetailsFields name={state.name} mobileNumber={state.mobileNumber} />
        <p>You pay the venue directly. Find and Play does not collect payment.</p>
        <div className="flex flex-wrap gap-2">
          <button
            type="submit"
            disabled={busy}
            className="min-h-12 cursor-pointer rounded-md bg-accent px-6 font-semibold text-accent-ink disabled:opacity-60"
          >
            {confirming ? "Confirming…" : "Confirm booking"}
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={() =>
              startReleasing(async () => setReleaseProblem((await releaseHold(reference)) ?? ""))
            }
            className="min-h-12 cursor-pointer rounded-md border border-line bg-surface px-6 font-semibold disabled:opacity-60"
          >
            {releasing ? "Releasing…" : "Release slots"}
          </button>
        </div>
        <p role="alert" className="font-semibold text-now">
          {busy ? "" : releaseProblem || state.message}
        </p>
      </form>
    </div>
  );
}

function Countdown({ secondsLeft }: { secondsLeft: number }) {
  const router = useRouter();
  const [left, setLeft] = useState(secondsLeft);

  useEffect(() => {
    // Counts from the server's number, so a wrong clock on the phone is harmless.
    const end = performance.now() + secondsLeft * 1000;
    const timer = setInterval(() => {
      const now = Math.max(Math.ceil((end - performance.now()) / 1000), 0);
      setLeft(now);
      if (now === 0) {
        clearInterval(timer);
        router.refresh();
      }
    }, 1000);
    return () => clearInterval(timer);
  }, [secondsLeft, router]);

  const minutes = Math.floor(left / 60);
  return (
    <p role="timer" className="flex items-baseline gap-3">
      <span
        className={`font-display text-4xl font-extrabold tabular-nums ${left < 60 ? "text-now" : ""}`}
      >
        {minutes}:{String(left % 60).padStart(2, "0")}
      </span>
      left to confirm these slots
    </p>
  );
}
