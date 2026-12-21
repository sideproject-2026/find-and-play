import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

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
    <html lang="en" className="h-full antialiased">
      <body className="flex min-h-full flex-col">
        <header className="border-b border-line bg-surface">
          <div className="mx-auto flex max-w-5xl items-center justify-between px-4">
            <Link href="/" className="py-3 text-lg font-bold">
              Find and Play
            </Link>
            <Link href="/courts" className="py-3 font-medium">
              All courts
            </Link>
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
