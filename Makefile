# Run the app locally: `make be` in one terminal, `make fe` in another, then open http://localhost:3000
#
# Backend settings come from backend/.env (copy backend/.env.example first). Postgres must be reachable at
# DB_HOST:DB_PORT; the database itself is created on first run inside the Docker container PG_CONTAINER.

-include backend/.env

PG_CONTAINER ?= postgres
PSQL = docker exec $(PG_CONTAINER) psql -U $(DB_USER) -tAc

.DEFAULT_GOAL := help
.PHONY: help be fe setup db-create migrate seed discover templates transport providers stays import usage test check-env

help: ## Show available targets
	@grep -hE '^[a-zA-Z_-]+:.*## ' Makefile | awk 'BEGIN {FS = ":.*## "} {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

be: setup ## Prepare the database and run the Go API on :8080
	cd backend && go run ./cmd

fe: frontend/node_modules ## Run the Next.js dev server on :3000 (talks to the API on :8080)
	cd frontend && pnpm dev

setup: check-env db-create migrate seed discover templates transport providers stays ## Create DB, migrate, seed destinations, discover places, seed templates and transport, discover rentals and stays

check-env:
	@test -f backend/.env || { echo "backend/.env is missing: cp backend/.env.example backend/.env"; exit 1; }
	@test -f frontend/.env || { echo "frontend/.env is missing: cp frontend/.env.example frontend/.env"; exit 1; }

db-create: ## Create the database in $(PG_CONTAINER) if it does not exist
	@$(PSQL) "SELECT 1 FROM pg_database WHERE datname = '$(DB_NAME)'" | grep -q 1 \
		|| { echo "Creating database $(DB_NAME) in container $(PG_CONTAINER)"; $(PSQL) 'CREATE DATABASE "$(DB_NAME)"'; }

migrate: ## Apply pending SQL migrations (golang-migrate CLI)
	cd backend && $(MAKE) --no-print-directory up

seed: ## Upsert destinations from backend/seeds/destinations.json (no Google calls)
	cd backend && go run ./cmd/cli seed-destinations --file seeds/destinations.json

discover: ## Find places on Google for destinations not refreshed in 25 days (7 calls each; force=1 redoes all)
	cd backend && go run ./cmd/cli discover-places $(if $(force),--force) $(if $(destination),--destination $(destination))

templates: ## Upsert curated itinerary templates (published only when every place resolves and validates)
	cd backend && go run ./cmd/cli seed-templates --file seeds/itinerary-templates.json

transport: ## Upsert curated transport (routes, arrival transfers, local prices, operators) from backend/seeds/transport.json
	cd backend && go run ./cmd/cli seed-transport --file seeds/transport.json

providers: ## Find rental providers on Google for destinations not refreshed in 25 days (3 calls each; force=1 redoes all)
	cd backend && go run ./cmd/cli discover-providers $(if $(force),--force) $(if $(destination),--destination $(destination))

stays: ## Upsert curated stay areas (backend/seeds/accommodation.json), then find places to stay on Google (6 calls per stale destination; force=1 redoes all)
	cd backend && go run ./cmd/cli seed-areas --file seeds/accommodation.json
	cd backend && go run ./cmd/cli discover-stays $(if $(force),--force) $(if $(destination),--destination $(destination))

import: ## Optional curated layer from a CSV (destination=da-lat file=seeds/places/da-lat.csv)
	cd backend && go run ./cmd/cli import-places --destination $(or $(destination),da-lat) --file $(or $(file),seeds/places/da-lat.csv)

usage: ## Google API calls this month vs. the free-tier caps
	cd backend && go run ./cmd/cli google-usage

test: ## Backend tests + frontend typecheck and lint
	cd backend && go test ./...
	cd frontend && pnpm exec tsc --noEmit && pnpm lint

frontend/node_modules: frontend/package.json frontend/pnpm-lock.yaml
	cd frontend && pnpm install
	@touch frontend/node_modules
