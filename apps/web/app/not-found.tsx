import Link from "next/link";

export default function NotFound() {
  return (
    <div className="mx-auto max-w-5xl px-4 py-16">
      <h1 className="text-3xl font-bold">Page not found</h1>
      <p className="mt-2 text-muted">
        This page does not exist, or the venue is no longer listed.
      </p>
      <Link href="/courts" className="mt-4 inline-flex min-h-11 items-center font-semibold underline">
        Browse all courts
      </Link>
    </div>
  );
}
