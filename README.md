# Find and Play

Find a pickleball court in Metro Manila: search venues by city or name, then see
courts, open hours, rates and amenities.

| Folder | What it is |
|---|---|
| `apps/api` | Go API |
| `apps/web` | Next.js website |
| `data/venues.csv` | Seed venues. All of them are made up; their photos are free-licence pictures of other places. |
| `docs/decisions` | One short file per technical decision |

## Run it locally

You need Go 1.24 or newer, Node 22.18 or newer, pnpm 10 and Docker.

Start the database and load the sample venues:

```sh
docker compose up -d
cd apps/api
go run ./cmd/api migrate
go run ./cmd/api seed ../../data/venues.csv
```

Start the API on http://localhost:8080:

```sh
go run ./cmd/api serve
```

In a second terminal, start the website on http://localhost:3000:

```sh
cd apps/web
pnpm install
pnpm dev
```

`.env.example` lists every setting. Locally only the Clerk keys are needed.

### Sign-in keys

Accounts use [Clerk](https://clerk.com). The website needs its keys to start. Ask
for access to the "Find and Play" app in Clerk, then save the development keys to
`apps/web/.env.local`, which Git ignores:

```sh
cd apps/web
npx clerk@latest auth login
npx clerk@latest link
npx clerk@latest env pull --file .env.local
```

The API does not read that file. Without `CLERK_SECRET_KEY` it still serves venues,
but accounts are switched off. To switch them on, from `apps/api`:

```sh
export CLERK_SECRET_KEY="$(sed -n 's/^CLERK_SECRET_KEY=//p' ../web/.env.local)"
go run ./cmd/api serve
```

In PowerShell:

```powershell
$env:CLERK_SECRET_KEY = (Select-String '^CLERK_SECRET_KEY=(.*)' ../web/.env.local).Matches[0].Groups[1].Value
go run ./cmd/api serve
```

## Tests

```sh
docker compose exec db createdb -U findandplay findandplay_test   # once
cd apps/api
TEST_DATABASE_URL='postgres://findandplay:findandplay@localhost:5432/findandplay_test?sslmode=disable' go test ./...
```

In PowerShell, set `$env:TEST_DATABASE_URL` first, then run `go test ./...`.
Without that variable the API tests are skipped.

```sh
cd apps/web
pnpm lint
pnpm typecheck
pnpm test
```

## API

| Method and path | Returns |
|---|---|
| `GET /v1/health` | API and database status |
| `GET /v1/cities` | Metro Manila cities with their number of approved venues |
| `GET /v1/amenities` | Amenity list |
| `GET /v1/venues` | Search: `city`, `q`, `setting` (`indoor` or `outdoor`), `maxPrice`, `sort` (`name` or `courts`), `page`, `pageSize` |
| `GET /v1/venues/{slug}` | Venue profile |
| `GET /v1/venues/{slug}/availability` | Hourly slots of each court on `date` (`YYYY-MM-DD`), from today to 14 days ahead |
| `GET /v1/me` | The signed-in player: `name`, `email`, `mobileNumber` |
| `PUT /v1/me` | Saves `name` and `mobileNumber` (Philippine numbers only) |
| `DELETE /v1/me` | Deletes the player's data and sign-in. Refused while a booking is upcoming |
| `POST /v1/bookings` | Holds 1 to 4 slots for 10 minutes: `venueSlug`, `courtId`, `date`, `hours` |
| `GET /v1/bookings/{reference}` | One of the player's own holds or bookings |
| `POST /v1/bookings/{reference}/confirm` | Confirms a hold. Needs a name and mobile number |
| `POST /v1/bookings/{reference}/release` | Gives the held slots back |
| `GET /v1/me/hold` | The slots the player is holding now, or 404 |

The `/v1/me` and `/v1/bookings` endpoints need `Authorization: Bearer <Clerk session token>` and
return 401 without a valid one.

Only approved venues are ever returned. Prices are whole pesos per court per
hour. Hours above 24 are past midnight, so 26 is 2 AM. Errors look like
`{"error": {"code": "...", "message": "..."}}`.

## Not built yet

Day, time and amenity filters, photo uploads, the owner portal, admin review,
My Bookings, cancelling, QR codes and online payment. Venues are not told about
bookings yet, so the site must not open to the public. The terms and privacy pages are drafts.
