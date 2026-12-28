import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "About us",
  description: "What Find and Play does, and how to use it to book a pickleball court.",
};

export default function AboutPage() {
  return (
    <div className="mx-auto max-w-5xl px-4 py-12 sm:py-20">
      <h1 className="text-5xl font-extrabold">About us</h1>
      <div className="mt-4 max-w-prose space-y-4 text-lg">
        <p>
          Find and Play helps you find a pickleball court in Metro Manila. Each
          venue page shows its courts, open hours, rates and amenities, so you can
          compare places before you go.
        </p>
        <p>
          Pick free slots on a venue page, and we hold them for 10 minutes while you
          check and confirm. You pay the venue directly.
        </p>
      </div>
      <Link
        href="/courts"
        className="mt-8 inline-flex min-h-12 items-center rounded-md bg-accent px-6 font-semibold text-accent-ink"
      >
        Find courts
      </Link>
    </div>
  );
}
