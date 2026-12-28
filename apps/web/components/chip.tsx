import Link from "next/link";
import type { ReactNode } from "react";

/** A rounded link that shows whether its filter is on. */
export function Chip({
  href,
  active,
  children,
}: {
  href: string;
  active: boolean;
  children: ReactNode;
}) {
  return (
    <Link
      href={href}
      aria-current={active ? "true" : undefined}
      className={`inline-flex min-h-11 items-center gap-2 rounded-full border px-4 ${
        active
          ? "border-court bg-court text-white"
          : "border-line bg-surface hover:border-court"
      }`}
    >
      {children}
    </Link>
  );
}
