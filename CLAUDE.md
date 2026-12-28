# Find and Play

Pickleball court finder for Metro Manila: a Go API (`apps/api`) over PostgreSQL
with PostGIS, and a Next.js website (`apps/web`) that reads from it. Discovery,
player accounts and booking without payment so far; `README.md` has setup, the endpoint list and what is not built.

## Commands

Database, from the repo root: `docker compose up -d`

API, from `apps/api`:

```sh
go run ./cmd/api migrate
go run ./cmd/api seed ../../data/venues.csv
go run ./cmd/api serve                    # :8080
gofmt -l . && go vet ./... && go test ./...
go test ./cmd/api -run TestProfileAndCities   # one test
```

Website, from `apps/web` (pnpm only):

```sh
pnpm dev                                  # :3000, needs the API running
pnpm lint && pnpm typecheck && pnpm test && pnpm build
node --test lib/format.test.ts            # one file
```

CI runs these same checks (`gofmt` must list nothing, Go tests use `-race`).

- **API tests skip silently unless `TEST_DATABASE_URL` is set**, so a passing
  `go test` may have tested nothing. README has the one-time database setup.
- The tests delete every venue and player, so the database name must end in `_test`.
- They assert counts from `data/venues.csv` (3 approved in Pasig, 10 approved in
  total). Changing the seed file means updating `cmd/api/api_test.go`.

## API

- `cmd/api/main.go` holds the subcommands and `routes()`. Each module is a package
  under `internal/`; `venues` is the pattern to copy: `handler.go` (HTTP and
  validation), `store.go` (SQL), `model.go` (JSON types).
- Standard library routing, `database/sql` with `lib/pq`, plain SQL. No framework
  or ORM (`docs/decisions/0001-go-backend.md`).
- Respond through `internal/web`: `web.JSON`, `web.Error`, and `web.Internal` for
  unexpected errors, which logs the cause and hides it from the caller.
- Load lists with `collect` in `store.go`, so an empty list encodes as `[]`, not `null`.
- Migrations are embedded from `internal/db/migrations`. Never edit a merged one;
  add the next number.
- Settings are real environment variables. The API does not read `.env` files.
- Private endpoints go through `auth.Require` and take the player from
  `auth.UserID`, never from the request (`docs/decisions/0002-sign-in.md`). They
  return 503 when a local API has no `CLERK_SECRET_KEY`.

## Website

- Read `apps/web/AGENTS.md` before writing Next.js code: this version differs from
  older ones, and its docs are in `apps/web/node_modules/next/dist/docs/`.
- `cacheComponents` is on. Components that fetch or await `params` or
  `searchParams` go inside `<Suspense>`, as the existing pages do.
- All API calls go through `lib/api.ts`. Its types mirror
  `apps/api/internal/venues/model.go` by hand, so **change both together**.
- Sign-in is Clerk. `proxy.ts` protects nothing: every private page and server
  action calls `auth()` itself and passes the session token to `lib/api.ts`.
- `pnpm test` runs on Node's own test runner: files are `lib/*.test.ts`, import
  with the `.ts` extension, and cannot use the `@/` alias.
- Tailwind 4 has no config file. Use the color tokens in `app/globals.css`
  (`bg-surface`, `text-muted`, `border-line`). The site has one light theme and no dark mode.

## Domain rules

- Only approved venues may leave the API. Every public query needs
  `status = 'approved'`; an unapproved venue is a 404.
- Hours are Philippine wall-clock integers. Above 24 is past midnight: 26 is 2 AM.
- "Today" is the date in `Asia/Manila`; use the `today` constant in `store.go`,
  never the server's date.
- Prices are whole pesos per court per hour. Null means no rate is in effect.
- Hours and rates are dated. Hours use the latest `effective_from` that is not in
  the future; rates also respect `effective_to`. Peak wins where bands overlap.
- Day 0 is Sunday, and bit 0 of `days_mask` is Sunday.
- A slot is taken by a confirmed booking or a hold that has not run out. Always
  compare `hold_expires_at` with `now()`: no job marks holds as expired.
- `booking_slots.starts_at` is the real start time. Compare that, not the hour,
  because 25 on Monday and 1 on Tuesday are the same slot.
- There is no payment gateway for now, whatever the specification says: the player
  confirms and pays the venue (`docs/decisions/0003-booking-without-payment.md`).
- Metro Manila only: 17 fixed cities, inserted by the first migration.

## Conventions

- `FP-`, `BR-` and `AC-` codes in comments refer to tickets, business rules and
  acceptance criteria in a development plan that is not in this repo.
- Record a significant technical decision as a short numbered file in `docs/decisions`.
- All seed venues are made up. Keep real venue data out of `data/venues.csv`.
