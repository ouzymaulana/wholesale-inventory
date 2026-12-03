# wholesale-inventory

Stock and sales tracking for Indonesian wholesale grocery stores (*toko grosir kelontong*). Owners record incoming goods and sales in pcs, dozens or boxes, sell at retail or wholesale prices, track customer credit and supplier debt, and see stock and profit on a dashboard. Several stores can sign up, and each store only sees its own data.

Work in progress. Built as a learning project: a Go backend written with the standard library and plain SQL, and a Next.js frontend.

## Stack

| Part | Choice |
|---|---|
| Backend | Go (`net/http`, `pgx`, `goose` migrations, `bcrypt`) |
| Database | PostgreSQL 18 |
| Frontend | Next.js, Tailwind CSS, shadcn/ui, Zustand (planned) |
| Local services | Docker Compose: PostgreSQL and Mailpit (catches outgoing email) |

## Run locally

Requirements: Go 1.27+, Docker, and [goose](https://github.com/pressly/goose) (`go install github.com/pressly/goose/v3/cmd/goose@latest`).

```sh
cp .env.example .env      # local settings
make db-up                # start PostgreSQL and Mailpit
make migrate-up           # create the tables
make run                  # API on http://localhost:8080
make test                 # go vet + tests (needs db-up)
```

Emails sent by the app appear at http://localhost:8025.

## API

Full reference with request and response examples: [`docs/openapi.yaml`](docs/openapi.yaml) (OpenAPI 3.1). View it as a page with `npx @redocly/cli preview-docs docs/openapi.yaml`, or open it in any Swagger/OpenAPI viewer.

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | Database reachable? |
| POST | `/api/register` | Create a store and its owner, email a verification link |
| POST | `/api/verify-email` | Confirm the email with the link's token |
| POST | `/api/verify-email/resend` | Email a new verification link |
| POST | `/api/login` | Start a session (HttpOnly cookie); email must be verified |
| POST | `/api/logout` | End the session |
| GET | `/api/me` | The logged-in user |
| POST | `/api/forgot-password` | Email a password reset link |
| POST | `/api/reset-password` | Set a new password and log out every session |

Requests that change data must send the header `X-Requested-With` (CSRF protection).

## Layout

```
backend/    Go API: main.go, internal/<feature>/, migrations/
frontend/   Next.js app (not started yet)
docs/       Implementation plan (PLAN.md) and API reference (openapi.yaml)
```
