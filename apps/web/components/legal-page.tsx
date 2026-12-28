import type { ReactNode } from "react";

/** A legal text that nobody qualified has approved yet, and says so. */
export function DraftLegalPage({ title, children }: { title: string; children: ReactNode }) {
  return (
    <article className="mx-auto max-w-5xl px-4 py-12">
      <h1 className="text-5xl font-extrabold">{title}</h1>
      <p className="mt-4 max-w-prose rounded-md border-2 border-accent bg-surface p-4 font-semibold">
        Draft. This text is a placeholder and must be reviewed by a qualified person
        before the site opens to the public.
      </p>
      <div className="mt-6 max-w-prose space-y-4 text-lg [&_h2]:pt-4 [&_h2]:text-2xl [&_h2]:font-bold [&_ul]:list-disc [&_ul]:space-y-1 [&_ul]:pl-6">
        {children}
      </div>
    </article>
  );
}
