import { Suspense } from "react";
import { CityChips } from "@/components/city-chips";
import { SearchForm } from "@/components/search-form";

/** Half a pickleball court from above: sidelines, kitchen line and centre line. */
function CourtLines() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 440 400"
      className="absolute inset-y-0 right-0 hidden h-full md:block"
      fill="none"
      stroke="white"
      strokeOpacity="0.35"
      strokeWidth="4"
    >
      <path d="M440 60H60V340H440M300 60V340M60 200H300" />
      <circle cx="180" cy="130" r="13" fill="#f28c28" stroke="none" />
    </svg>
  );
}

export default function HomePage() {
  return (
    <>
      <section className="relative overflow-hidden bg-court text-white">
        <CourtLines />
        <div className="relative mx-auto max-w-5xl px-4 py-16 sm:py-24">
          <h1 className="max-w-lg text-4xl font-bold text-balance sm:text-5xl">
            Find a pickleball court in Metro Manila
          </h1>
          <p className="mt-4 mb-8 max-w-md text-lg">
            Compare open hours, rates and amenities, then contact the venue to
            book.
          </p>
          <SearchForm />
        </div>
      </section>
      <section className="mx-auto max-w-5xl px-4 py-12">
        <h2 className="mb-4 text-2xl font-bold">Browse by city</h2>
        <Suspense fallback={<p className="text-muted">Loading cities…</p>}>
          <CityChips />
        </Suspense>
      </section>
    </>
  );
}
