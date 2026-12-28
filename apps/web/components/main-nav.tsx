"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const LINKS = [
  { href: "/courts", label: "Courts", sections: ["/courts", "/venues"] },
  { href: "/about", label: "About us", sections: ["/about"] },
];

/** The menu with the current section marked. Needs a Suspense boundary. */
export function MainNav() {
  return <NavLinks pathname={usePathname()} />;
}

/** The menu alone, also used as the fallback before the path is known. */
export function NavLinks({ pathname = "" }: { pathname?: string }) {
  return (
    <ul className="flex gap-8">
      {LINKS.map(({ href, label, sections }) => {
        const active = sections.some(
          (s) => pathname === s || pathname.startsWith(`${s}/`),
        );
        return (
          <li key={href}>
            <Link
              href={href}
              aria-current={pathname === href ? "page" : active ? "true" : undefined}
              className={`flex min-h-11 items-center border-b-[3px] pt-[3px] font-semibold sm:min-h-15 ${
                active ? "border-accent" : "border-transparent hover:border-line"
              }`}
            >
              {label}
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
