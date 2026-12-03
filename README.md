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

## API so far

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | Database reachable? |
| POST | `/api/register` | Create a store and its owner |
| POST | `/api/login` | Start a session (HttpOnly cookie) |
| GET | `/api/me` | The logged-in user |

Requests that change data must send the header `X-Requested-With` (CSRF protection).

## Layout

```
backend/    Go API: main.go, internal/<feature>/, migrations/
frontend/   Next.js app (not started yet)
docs/       Implementation plan
```
