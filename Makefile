# Short commands for daily work. Run them from the repo root (where this file is).
# Example: make db-up, make migrate-up, make run

include .env
export

GOOSE = $(HOME)/go/bin/goose -dir backend/migrations postgres "$(DATABASE_URL)"

db-up:            ## start PostgreSQL and Mailpit
	docker compose up -d

db-stop:          ## stop them (data is kept)
	docker compose stop

migrate-up:       ## apply new migrations
	$(GOOSE) up

migrate-down:     ## undo the last migration
	$(GOOSE) down

migrate-status:   ## list applied migrations
	$(GOOSE) status

run:              ## start the Go API on localhost:8080
	cd backend && go run .

test:             ## run Go tests (needs db-up)
	cd backend && go vet ./... && go test ./...

.PHONY: db-up db-stop migrate-up migrate-down migrate-status run test
