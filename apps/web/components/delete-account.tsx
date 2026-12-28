"use client";

import { useClerk } from "@clerk/nextjs";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { deleteAccount } from "@/app/account/actions";

export function DeleteAccount() {
  const { signOut } = useClerk();
  const router = useRouter();
  const [asking, setAsking] = useState(false);
  const [error, setError] = useState("");
  const [deleting, startDeleting] = useTransition();

  function confirm() {
    startDeleting(async () => {
      const problem = await deleteAccount();
      if (problem) {
        setError(problem);
        return;
      }
      // The session ended with the account, so signing out may be refused.
      await signOut({ redirectUrl: "/" }).catch(() => router.push("/"));
    });
  }

  return (
    <section className="mt-10 border-t border-line pt-6">
      <h2 className="text-2xl font-bold">Delete your account</h2>
      <p className="mt-1 text-muted">
        This removes your sign-in, name, email and mobile number. It cannot be undone.
      </p>
      {asking ? (
        <div className="mt-4 flex flex-wrap gap-2">
          <button
            type="button"
            onClick={confirm}
            disabled={deleting}
            className="min-h-12 cursor-pointer rounded-md bg-now px-6 font-semibold text-white disabled:opacity-60"
          >
            {deleting ? "Deleting…" : "Yes, delete my account"}
          </button>
          <button
            type="button"
            autoFocus
            onClick={() => setAsking(false)}
            disabled={deleting}
            className="min-h-12 cursor-pointer rounded-md border border-line bg-surface px-6 font-semibold"
          >
            Keep my account
          </button>
        </div>
      ) : (
        <button
          type="button"
          onClick={() => setAsking(true)}
          className="mt-4 min-h-12 cursor-pointer rounded-md border border-line bg-surface px-6 font-semibold"
        >
          Delete my account
        </button>
      )}
      <p role="alert" className="mt-2 font-semibold text-now">
        {error}
      </p>
    </section>
  );
}
