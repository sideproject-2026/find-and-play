/** Three steps, each with a small picture of what that step looks like. */
export function HowTo() {
  return (
    <ol className="grid gap-4 md:grid-cols-3">
      <li className="flex flex-col rounded-lg bg-court p-6 text-white">
        <div aria-hidden="true" className="mb-8 flex h-24 items-center">
          <div className="flex w-full items-center gap-3 rounded-md bg-white px-4 py-3 text-[#0d2436]">
            <svg viewBox="0 0 20 20" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2">
              <circle cx="8.5" cy="8.5" r="5.5" />
              <path d="m13 13 5 5" />
            </svg>
            Pasig
          </div>
        </div>
        <Step n={1} title="Search your city">
          Type a city or a venue name to see the courts there.
        </Step>
      </li>
      <li className="flex flex-col rounded-lg border-2 border-court bg-surface p-6">
        <div aria-hidden="true" className="mb-8 flex h-24 flex-col justify-center gap-2 text-sm font-semibold">
          <div className="flex gap-1">
            <span className="w-3/5 rounded-sm bg-court px-3 py-2 text-white">Off-peak</span>
            <span className="flex-1 rounded-sm bg-accent px-3 py-2 text-accent-ink">Peak</span>
          </div>
          <div className="flex justify-between font-normal text-muted">
            <span>Morning</span>
            <span>Night</span>
          </div>
        </div>
        <Step n={2} title="Compare hours and rates">
          Peak hours cost more. Check when they start before you pick a time.
        </Step>
      </li>
      <li className="flex flex-col rounded-lg bg-accent p-6 text-accent-ink">
        <div aria-hidden="true" className="mb-8 flex h-24 flex-col justify-center gap-2 text-sm">
          <div className="flex gap-1 font-semibold">
            <span className="flex-1 rounded-sm bg-white px-3 py-2 text-[#0d2436]">6 PM</span>
            <span className="flex-1 rounded-sm bg-court px-3 py-2 text-white">7 PM</span>
            <span className="flex-1 rounded-sm bg-court px-3 py-2 text-white">8 PM</span>
          </div>
          <span>Court 2, 7 PM to 9 PM</span>
        </div>
        <Step n={3} title="Book your slots">
          Pick up to 4 hours on a court and confirm. You pay the venue directly.
        </Step>
      </li>
    </ol>
  );
}

function Step({ n, title, children }: { n: number; title: string; children: string }) {
  return (
    <>
      <h3 className="text-2xl font-extrabold">
        {n}. {title}
      </h3>
      <p className="mt-2">{children}</p>
    </>
  );
}
