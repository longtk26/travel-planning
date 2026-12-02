#!/bin/sh
# Commands (the image's CMD defaults to "api"):
#   api        apply pending migrations (MIGRATE_ON_START=true by default), then run the HTTP API
#   migrate    apply pending migrations and exit
#   setup      migrate, seed and discover: the same steps as `make be` before the API starts (Google calls are
#              capped by the app's monthly/daily budgets). Safe to run on every release: seeds are upserts and
#              discovery skips fresh destinations; a failed Google step is reported but never fails the release.
#   worker     Google snapshot refresh + discovery for stale destinations every WORKER_EVERY (default 6h)
#   cli ARGS   any CLI command, e.g. `cli google-usage`, `cli discover-places --destination da-lat --force`
set -e

# golang-migrate needs a URL; build it from the app's DB_* settings unless DB_URL is given.
# Special characters in DB_PASSWORD must be URL-encoded in DB_URL; set DB_URL yourself in that case.
db_url() {
  if [ -n "$DB_URL" ]; then
    echo "$DB_URL"
  else
    echo "postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT:-5432}/${DB_NAME}?sslmode=${DB_SSLMODE:-disable}"
  fi
}

# Steps that call Google are skipped without a key (the app then runs on curated data only). A failure (daily
# budget reached, Google down) is reported and the rest continues: the worker retries stale destinations later.
with_google() {
  if [ -z "$GOOGLE_PLACES_API_KEY" ]; then
    echo "GOOGLE_PLACES_API_KEY is empty: skipping $1"
  elif ! ./cli "$@"; then
    echo "WARNING: $1 failed; the worker retries it on its next pass" >&2
  fi
}

migrate_up() {
  echo "Applying migrations..."
  migrate -path /app/migrations -database "$(db_url)" up
}

cmd="${1:-api}"
[ $# -gt 0 ] && shift

case "$cmd" in
  api)
    if [ "${MIGRATE_ON_START:-true}" = "true" ]; then migrate_up; fi
    exec /app/api
    ;;
  migrate)
    migrate_up
    ;;
  setup)
    migrate_up
    cd /app
    ./cli seed-destinations --file seeds/destinations.json
    with_google discover-places
    ./cli seed-templates --file seeds/itinerary-templates.json
    ./cli seed-transport --file seeds/transport.json
    with_google discover-providers
    ./cli seed-areas --file seeds/accommodation.json
    with_google discover-stays
    ;;
  worker)
    cd /app
    exec ./cli sync-places --every "${WORKER_EVERY:-6h}"
    ;;
  cli)
    cd /app
    exec ./cli "$@"
    ;;
  *)
    exec "$cmd" "$@"
    ;;
esac
