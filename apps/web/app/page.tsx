import Link from "next/link";
import { Suspense } from "react";
import { CityChips } from "@/components/city-chips";
import { HowTo } from "@/components/how-to";
import { MoreVenues } from "@/components/more-venues";
import { SearchForm } from "@/components/search-form";
import { TopCourts } from "@/components/top-courts";

/** Half a pickleball court from above: a blue hard court set in the grass. */
function CourtLines() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 440 400"
      className="absolute top-0 -right-40 hidden h-[28rem] lg:block xl:right-0"
      fill="none"
    >
      <defs>
        {/* Fine sand grain, like the coating on a real hard court. */}
        <filter id="grit" x="0" y="0" width="100%" height="100%">
          <feTurbulence type="fractalNoise" baseFrequency="1.1" numOctaves="2" seed="4" />
          <feColorMatrix values="0 0 0 0 1  0 0 0 0 1  0 0 0 0 1  0 3 0 0 -1.4" />
          <feComposite in2="SourceGraphic" operator="in" />
        </filter>
        <linearGradient id="light" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="white" stopOpacity="0.14" />
          <stop offset="1" stopColor="black" stopOpacity="0.16" />
        </linearGradient>
        <filter id="soft" x="-50%" y="-50%" width="200%" height="200%">
          <feGaussianBlur stdDeviation="3" />
        </filter>
        <radialGradient id="ball" cx="0.35" cy="0.3" r="0.8">
          <stop offset="0" stopColor="#ffc07a" />
          <stop offset="0.5" stopColor="#f28c28" />
          <stop offset="1" stopColor="#a9520c" />
        </radialGradient>
      </defs>
      {/* Shadow, surround, playing area, then the darker kitchen by the net. */}
      <path d="M440 34H36V370H440Z" fill="black" opacity="0.6" filter="url(#soft)" />
      <path d="M440 32H32V368H440Z" fill="#0b4a78" />
      <path d="M440 60H60V340H440Z" fill="#1c78b8" />
      <path d="M440 60H300V340H440Z" fill="#0f5e96" />
      <path d="M440 32H32V368H440Z" fill="url(#light)" />
      <path d="M440 32H32V368H440Z" fill="white" opacity="0.13" filter="url(#grit)" />
      <path
        d="M440 60H60V340H440M300 60V340M60 200H300"
        stroke="white"
        strokeWidth="5"
        opacity="0.94"
      />
      <ellipse cx="188" cy="141" rx="18" ry="14" fill="black" opacity="0.55" filter="url(#soft)" />
      <circle cx="180" cy="130" r="17" fill="url(#ball)" />
      <g fill="#5c2a04">
        <circle cx="180" cy="130" r="2.6" />
        <circle cx="180" cy="120" r="2.2" />
        <circle cx="188.7" cy="125" r="2.2" />
        <circle cx="188.7" cy="135" r="2.2" />
        <circle cx="180" cy="140" r="2.2" />
        <circle cx="171.3" cy="135" r="2.2" />
        <circle cx="171.3" cy="125" r="2.2" />
      </g>
    </svg>
  );
}

/** Mown grass. The dark side keeps the white headline readable. */
function Grass() {
  return (
    <div aria-hidden="true" className="absolute inset-0">
      <div className="absolute inset-0 bg-[url(/grass.webp)] bg-size-[512px]" />
      <div className="absolute inset-0 bg-[repeating-linear-gradient(100deg,rgb(0_0_0/0.22)_0_140px,rgb(190_230_120/0.1)_140px_280px)]" />
      <div className="absolute inset-0 bg-black/45 lg:bg-transparent lg:bg-linear-to-r lg:from-black/65 lg:via-black/45 lg:to-transparent" />
    </div>
  );
}

export default function HomePage() {
  return (
    <>
      <section className="relative overflow-hidden bg-[#1f4a1a] text-white">
        <Grass />
        <CourtLines />
        <div className="relative mx-auto max-w-5xl px-4 pt-14 pb-44 sm:pt-20">
          <h1 className="max-w-2xl text-5xl leading-[0.95] font-black text-balance italic sm:text-7xl">
            Find a pickleball court in Metro Manila
          </h1>
          <p className="mt-4 mb-8 max-w-md text-lg">
            Compare open hours, rates and amenities, then book your slots. You pay
            the venue directly.
          </p>
          <SearchForm />
        </div>
      </section>

      <div className="mx-auto max-w-5xl px-4 pb-20">
        {/* The board overlaps the hero. */}
        <section
          aria-labelledby="top-courts"
          className="relative -mt-28 overflow-hidden rounded-2xl border border-line bg-surface"
        >
          <div className="px-4 pt-6 pb-5 sm:px-6">
            <h2 id="top-courts" className="text-4xl font-extrabold">
              Top 5 places to play
            </h2>
            <p className="text-muted">
              The venues with the most courts, with today’s rates per court per
              hour.
            </p>
          </div>
          <Suspense
            fallback={<p className="min-h-96 px-4 text-muted sm:px-6">Loading courts…</p>}
          >
            <TopCourts />
          </Suspense>
        </section>

        <section className="mt-14">
          <h2 className="mb-4 text-4xl font-extrabold">Browse by city</h2>
          <Suspense fallback={<p className="text-muted">Loading cities…</p>}>
            <CityChips />
          </Suspense>
        </section>

        <section className="mt-20">
          <div className="mb-4 flex flex-wrap items-center justify-between gap-x-6">
            <h2 className="text-4xl font-extrabold">More venues</h2>
            <Link href="/courts" className="py-3 font-semibold underline">
              See all courts
            </Link>
          </div>
          <Suspense fallback={<p className="min-h-96 text-muted">Loading venues…</p>}>
            <MoreVenues />
          </Suspense>
        </section>

        <section className="mt-20">
          <h2 className="mb-6 text-4xl font-extrabold">How to book a court</h2>
          <HowTo />
        </section>
      </div>
    </>
  );
}
