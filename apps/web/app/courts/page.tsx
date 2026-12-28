import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { CourtFilters } from "@/components/court-filters";
import { SearchForm } from "@/components/search-form";
import { VenueCard } from "@/components/venue-card";
import { searchVenues } from "@/lib/api";
import { courtsUrl, first, parseSearch } from "@/lib/search";

export const metadata: Metadata = { title: "Courts" };

type Query = Awaited<PageProps<"/courts">["searchParams"]>;

export default function CourtsPage({ searchParams }: PageProps<"/courts">) {
  return (
    <div className="mx-auto max-w-5xl px-4 py-8">
      <h1 className="mb-4 text-5xl font-extrabold">Pickleball courts</h1>
      <Suspense fallback={<p className="text-muted">Loading courts…</p>}>
        <Results searchParams={searchParams} />
      </Suspense>
    </div>
  );
}

async function Results({ searchParams }: { searchParams: Promise<Query> }) {
  const query = await searchParams;
  const search = parseSearch(query);
  const page = Math.min(Math.max(parseInt(first(query.page), 10) || 1, 1), 1000);
  const result = await searchVenues({ ...search, page });
  const lastPage = Math.max(Math.ceil(result.total / result.pageSize), 1);

  return (
    <>
      {/* The key resets the input when the search changes by link. */}
      <SearchForm key={courtsUrl(search)} search={search} />
      <CourtFilters search={search} />
      {result.total === 0 ? (
        <div className="rounded-lg border border-line bg-surface p-8">
          <h2 className="text-xl font-semibold">No courts found</h2>
          <p className="mt-1 text-muted">
            Try another city, remove a filter or type a shorter name.
          </p>
          <Link
            href="/courts"
            className="mt-2 inline-flex min-h-11 items-center font-semibold underline"
          >
            Show all courts
          </Link>
        </div>
      ) : (
        <>
          <p className="mb-4 text-muted">
            {result.total} {result.total === 1 ? "venue" : "venues"}
          </p>
          <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {result.items.map((venue) => (
              <li key={venue.slug}>
                <VenueCard venue={venue} />
              </li>
            ))}
          </ul>
          {lastPage > 1 && (
            <nav aria-label="Pages" className="mt-8 flex items-center gap-6">
              {page > 1 && (
                <Link className="py-3 font-semibold underline" href={courtsUrl(search, Math.min(page - 1, lastPage))}>
                  Previous
                </Link>
              )}
              <span className="text-muted">
                Page {page} of {lastPage}
              </span>
              {page < lastPage && (
                <Link className="py-3 font-semibold underline" href={courtsUrl(search, page + 1)}>
                  Next
                </Link>
              )}
            </nav>
          )}
        </>
      )}
    </>
  );
}
