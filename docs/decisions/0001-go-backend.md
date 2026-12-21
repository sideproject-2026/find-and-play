# 0001: Go for the API

Date: 2026-12-21. Status: accepted.

## Decision

The API is written in Go. This replaces the NestJS and Prisma choice in the
development plan. PostgreSQL with PostGIS, Next.js and Clerk stay as planned.

## What follows from it

- One Go module, `apps/api`, with one package per module under `internal/`.
- Routing uses the standard library. Database access uses `database/sql` with
  the `lib/pq` driver and plain SQL. PostGIS works without special support.
- Migrations are SQL files in `apps/api/internal/db/migrations`, built into the
  binary and applied by `api migrate`. Never edit one that has been merged; add
  the next number.
- Go and TypeScript cannot share zod schemas, so there is no `packages/shared`.
  `apps/web/lib/api.ts` mirrors the Go types by hand. Once the API grows, move
  to an OpenAPI file and generate the client from it (FP-115).
- With one JavaScript app there is no need for Turborepo yet.
