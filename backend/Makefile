run:
	go run cmd/main.go
test:
	go test ./...
db:
	docker compose up -d --wait postgres
gorm-gen:
	gorm gen -i ./app/models -o ./app/generated
newmg:
	migrate create -ext sql -dir migrations $(name)
up:
	@bash scripts/migrate-up.sh $(version)
upto:
	@bash scripts/migrate-upto.sh $(version)
down:
	@bash scripts/migrate-down.sh $(version)
downto:
	@bash scripts/migrate-downto.sh $(version)

# Discovery data jobs (Epic 1)
seed:
	go run ./cmd/cli seed-destinations --file seeds/destinations.json
import:
	go run ./cmd/cli import-places --destination $(or $(destination),da-lat) --file $(or $(file),seeds/places/da-lat.csv)
sync:
	go run ./cmd/cli sync-places
worker:
	go run ./cmd/cli sync-places --every $(or $(every),6h)
recompute:
	go run ./cmd/cli recompute-scores --destination "$(destination)"
usage:
	go run ./cmd/cli google-usage

# Itinerary planning (Epic 2): curated templates, after places are discovered
templates:
	go run ./cmd/cli seed-templates --file seeds/itinerary-templates.json

# Transportation (Epic 3): curated routes/prices, then rental providers from Google
transport:
	go run ./cmd/cli seed-transport --file seeds/transport.json
providers:
	go run ./cmd/cli discover-providers $(if $(force),--force) $(if $(destination),--destination $(destination))

# Accommodation (Epic 4): curated areas, then places to stay from Google
areas:
	go run ./cmd/cli seed-areas --file seeds/accommodation.json
stays:
	go run ./cmd/cli discover-stays $(if $(force),--force) $(if $(destination),--destination $(destination))

.PHONY: run test db gorm-gen newmg up upto down downto seed import sync worker recompute usage templates transport providers areas stays
