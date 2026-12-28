import type { Metadata } from "next";
import { ClerkProvider } from "@clerk/nextjs";
import { Sofia_Sans, Sofia_Sans_Condensed } from "next/font/google";
import Link from "next/link";
import { Suspense } from "react";
import { AccountMenu } from "@/components/account-menu";
import { Logo } from "@/components/logo";
import { MainNav, NavLinks } from "@/components/main-nav";
import { ACCOUNT_URL, SIGN_IN_URL, SIGN_UP_URL } from "@/lib/auth-urls";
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

// The colors of the sign-in forms are in globals.css.
const appearance = { options: { termsPageUrl: "/terms", privacyPageUrl: "/privacy" } };

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${body.variable} ${display.variable} h-full antialiased`}>
      <body className="flex min-h-full flex-col">
        <ClerkProvider
          appearance={appearance}
          signInUrl={SIGN_IN_URL}
          signUpUrl={SIGN_UP_URL}
          signInFallbackRedirectUrl="/"
          signUpFallbackRedirectUrl={ACCOUNT_URL}
          afterSignOutUrl="/"
        >
          <header className="border-b border-line bg-surface">
            <div className="mx-auto flex max-w-5xl flex-wrap items-center px-4 sm:gap-x-8">
              <Link href="/" className="mr-auto pt-3 pb-1 sm:py-3">
                <Logo />
              </Link>
              <nav aria-label="Main" className="order-last w-full sm:order-none sm:w-auto">
                <Suspense fallback={<NavLinks />}>
                  <MainNav />
                </Suspense>
              </nav>
              <AccountMenu />
            </div>
          </header>
          <main className="flex-1">{children}</main>
          <footer className="border-t border-line">
            <div className="mx-auto flex max-w-5xl flex-wrap items-center gap-x-6 px-4 py-4 text-sm text-muted">
              <p className="mr-auto">
                Pickleball courts in Metro Manila. All times are Philippine time.
              </p>
              <Link href="/terms" className="py-3 underline">
                Terms
              </Link>
              <Link href="/privacy" className="py-3 underline">
                Privacy
              </Link>
            </div>
          </footer>
        </ClerkProvider>
      </body>
    </html>
  );
}
