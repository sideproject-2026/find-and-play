/** A magnifying glass with a pickleball as its lens. app/icon.svg is the same mark. */
export function Logo() {
  return (
    <span className="flex items-center gap-2">
      <svg aria-hidden="true" viewBox="0 0 32 32" className="h-9 w-9">
        <path d="m20 20 8 8" stroke="currentColor" strokeWidth="5" strokeLinecap="round" />
        <circle cx="13" cy="13" r="11.5" fill="var(--accent)" />
        <g fill="var(--accent-ink)">
          <circle cx="13" cy="13" r="1.9" />
          <circle cx="13" cy="6.5" r="1.7" />
          <circle cx="18.6" cy="9.75" r="1.7" />
          <circle cx="18.6" cy="16.25" r="1.7" />
          <circle cx="13" cy="19.5" r="1.7" />
          <circle cx="7.4" cy="16.25" r="1.7" />
          <circle cx="7.4" cy="9.75" r="1.7" />
        </g>
      </svg>
      <span className="font-display text-2xl leading-none font-black italic">
        Find and Play
      </span>
    </span>
  );
}
