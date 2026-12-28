import type { Metadata } from "next";
import { Sofia_Sans, Sofia_Sans_Condensed } from "next/font/google";
import Link from "next/link";
import { Suspense } from "react";
import { Logo } from "@/components/logo";
import { MainNav, NavLinks } from "@/components/main-nav";
import "./globals.css";

// Sofia Sans has no peso sign. Without Next's Arial-based fallback, that sign comes
// from the system font listed in globals.css, which draws it clearly.
const body = Sofia_Sans({
  subsets: ["latin"],
  adjustFontFallback: false,
  variable: "--font-body",
});
const display = Sofia_Sans_Condensed({
  subsets: ["latin"],
  style: ["normal", "italic"],
  variable: "--font-heading",
});

export const metadata: Metadata = {
  title: {
    default: "Find and Play: pickleball courts in Metro Manila",
    template: "%s | Find and Play",
  },
  description:
    "Find pickleball courts in Metro Manila. Compare open hours, rates and amenities.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${body.variable} ${display.variable} h-full antialiased`}>
      <body className="flex min-h-full flex-col">
        <header className="border-b border-line bg-surface">
          <div className="mx-auto flex max-w-5xl flex-col px-4 sm:flex-row sm:items-center sm:justify-between">
            <Link href="/" className="self-start pt-3 pb-1 sm:py-3">
              <Logo />
            </Link>
            <nav aria-label="Main">
              <Suspense fallback={<NavLinks />}>
                <MainNav />
              </Suspense>
            </nav>
          </div>
        </header>
        <main className="flex-1">{children}</main>
        <footer className="border-t border-line">
          <p className="mx-auto max-w-5xl px-4 py-6 text-sm text-muted">
            Pickleball courts in Metro Manila. All times are Philippine time.
          </p>
        </footer>
      </body>
    </html>
  );
}
