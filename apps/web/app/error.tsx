"use client";

import { useEffect } from "react";

export default function ErrorPage({
  error,
  retry,
}: {
  error: unknown;
  retry: () => void;
}) {
  useEffect(() => console.error(error), [error]);
  return (
    <div className="mx-auto max-w-5xl px-4 py-16">
      <h1 className="text-3xl font-bold">We could not load this page</h1>
      <p className="mt-2 text-muted">
        This information is not available right now. Please try again in a moment.
      </p>
      <button
        type="button"
        onClick={() => retry()}
        className="mt-6 min-h-12 rounded-md bg-accent px-6 font-semibold text-accent-ink"
      >
        Try again
      </button>
    </div>
  );
}
