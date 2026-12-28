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

No settings are needed locally. `.env.example` lists what a deployed copy needs.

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

Only approved venues are ever returned. Prices are whole pesos per court per
hour. Hours above 24 are past midnight, so 26 is 2 AM. Errors look like
`{"error": {"code": "...", "message": "..."}}`.

## Not built yet

Day, time and amenity filters, photo uploads, the owner portal, admin review,
sign-in, booking and payments.
