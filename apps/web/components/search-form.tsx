import type { CourtSearch } from "@/lib/search";

/**
 * A typed search covers every city, so it drops any selected city. It keeps the
 * court type and price.
 */
export function SearchForm({ search }: { search?: CourtSearch }) {
  return (
    <form action="/courts" className="flex max-w-xl flex-col gap-2 sm:flex-row">
      <label htmlFor="q" className="sr-only">
        City or venue name
      </label>
      <input
        id="q"
        name="q"
        type="search"
        defaultValue={search?.q}
        maxLength={100}
        placeholder="City or venue name"
        className="min-h-12 flex-1 rounded-md border border-line bg-surface px-4 text-ink placeholder:text-muted"
      />
      {search?.setting && <input type="hidden" name="setting" value={search.setting} />}
      {search?.maxPrice && <input type="hidden" name="maxPrice" value={search.maxPrice} />}
      <button
        type="submit"
        className="min-h-12 rounded-md bg-accent px-6 font-semibold text-accent-ink"
      >
        Find courts
      </button>
    </form>
  );
}
