// Command cli runs discovery data jobs: seeding, CSV import, Google sync and score recompute.
//
//	go run ./cmd/cli seed-destinations --file seeds/destinations.json
//	go run ./cmd/cli discover-places [--destination da-nang] [--force]
//	go run ./cmd/cli import-places --destination da-lat --file seeds/places/da-lat.csv
//	go run ./cmd/cli sync-places [--every 6h]   (discovery for stale destinations + snapshot refresh)
//	go run ./cmd/cli recompute-scores [--destination da-lat]
//	go run ./cmd/cli google-usage
//	go run ./cmd/cli seed-templates --file seeds/itinerary-templates.json
//	go run ./cmd/cli seed-transport --file seeds/transport.json
//	go run ./cmd/cli discover-providers [--destination da-lat] [--force]
//	go run ./cmd/cli seed-areas --file seeds/accommodation.json
//	go run ./cmd/cli discover-stays [--destination da-lat] [--force]
//	go run ./cmd/cli prepare-destinations   (destinations requested by travellers; the API also does it in the background)
//	go run ./cmd/cli purge-payouts   (members' bank details past their expiry; sync-places runs it too)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longtk26/travel-planning/backend/app"
	accommodationdto "github.com/longtk26/travel-planning/backend/app/modules/accommodation/dto"
	stayin "github.com/longtk26/travel-planning/backend/app/modules/accommodation/ports/in"
	"github.com/longtk26/travel-planning/backend/app/modules/discovery/dto"
	discoveryin "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/in"
	discoveryout "github.com/longtk26/travel-planning/backend/app/modules/discovery/ports/out"
	itinerarydto "github.com/longtk26/travel-planning/backend/app/modules/itinerary/dto"
	itineraryin "github.com/longtk26/travel-planning/backend/app/modules/itinerary/ports/in"
	transportdto "github.com/longtk26/travel-planning/backend/app/modules/transport/dto"
	transportin "github.com/longtk26/travel-planning/backend/app/modules/transport/ports/in"
	"go.uber.org/fx"
)

const usage = `usage: cli <command> [flags]

commands:
  seed-destinations  --file seeds/destinations.json
  discover-places    [--destination <slug>] [--force]   find places on Google (skips fresh destinations)
  import-places      --destination <slug> --file <csv>
  sync-places        [--every 6h]   discover stale destinations + refresh Google snapshots, once or repeatedly
  recompute-scores   [--destination <slug>]   all destinations when omitted
  google-usage       this month's Google calls per SKU vs. the configured caps
  seed-templates     --file seeds/itinerary-templates.json   curated itinerary templates (needs discovered places)
  seed-transport     --file seeds/transport.json   curated routes, arrival transfers, local prices, operators
  discover-providers [--destination <slug>] [--force]   rental providers on Google (~3 calls per destination)
  seed-areas         --file seeds/accommodation.json   curated areas to stay in, with typical prices
  discover-stays     [--destination <slug>] [--force]   places to stay on Google (~6 calls per destination)
  purge-payouts      delete members' bank details past their expiry (30 days after the trip)
  prepare-destinations  prepare queued destinations requested by travellers (the API does it in the background too)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(command string, args []string) error {
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	file := fs.String("file", "", "input file")
	destination := fs.String("destination", "", "destination slug")
	every := fs.Duration("every", 0, "repeat interval for sync-places (0 = run once)")
	force := fs.Bool("force", false, "discover-places: ignore the refresh window")
	_ = fs.Parse(args)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	gin.SetMode(gin.ReleaseMode) // routes are registered by the shared container but never served
	var jobs discoveryin.IDiscoveryJobs
	var itineraryJobs itineraryin.IItineraryJobs
	var transportJobs transportin.ITransportJobs
	var stayJobs stayin.IAccommodationJobs
	fxApp := app.BuildCLIContainer(fx.Populate(&jobs, &itineraryJobs, &transportJobs, &stayJobs))
	if err := fxApp.Start(ctx); err != nil {
		return err
	}
	defer func() { _ = fxApp.Stop(context.Background()) }()

	switch command {
	case "seed-destinations":
		return seedDestinations(ctx, jobs, orDefault(*file, "seeds/destinations.json"))
	case "import-places":
		if *destination == "" || *file == "" {
			return fmt.Errorf("import-places requires --destination and --file")
		}
		return importPlaces(ctx, jobs, *destination, *file)
	case "discover-places":
		result, err := jobs.DiscoverPlaces(ctx, *destination, *force)
		if err != nil {
			return err
		}
		return printJSON(result)
	case "sync-places":
		return syncPlaces(ctx, jobs, transportJobs, stayJobs, itineraryJobs, *every)
	case "recompute-scores":
		if err := jobs.RecomputeScores(ctx, *destination); err != nil {
			return err
		}
		fmt.Println("scores recomputed")
		return nil
	case "google-usage":
		report, err := jobs.GoogleUsageReport(ctx)
		if err != nil {
			return err
		}
		return printJSON(report)
	case "seed-templates":
		return seedTemplates(ctx, itineraryJobs, orDefault(*file, "seeds/itinerary-templates.json"))
	case "seed-transport":
		return seedTransport(ctx, transportJobs, orDefault(*file, "seeds/transport.json"))
	case "discover-providers":
		result, err := transportJobs.DiscoverProviders(ctx, *destination, *force)
		if err != nil {
			return err
		}
		if !result.Enabled {
			fmt.Fprintln(os.Stderr, "GOOGLE_PLACES_API_KEY is not set: skipping rental provider discovery")
		}
		return printJSON(result)
	case "seed-areas":
		return seedAreas(ctx, stayJobs, orDefault(*file, "seeds/accommodation.json"))
	case "discover-stays":
		result, err := stayJobs.DiscoverStays(ctx, *destination, *force)
		if err != nil {
			return err
		}
		if !result.Enabled {
			fmt.Fprintln(os.Stderr, "GOOGLE_PLACES_API_KEY is not set: skipping stay discovery")
		}
		return printJSON(result)
	case "prepare-destinations":
		n := 0
		for {
			worked, err := jobs.PrepareDestinations(ctx)
			if err != nil {
				return err
			}
			if !worked {
				break
			}
			n++
		}
		fmt.Printf("%d destination(s) prepared\n", n)
		return nil
	case "purge-payouts":
		n, err := itineraryJobs.PurgePayouts(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("%d expired payout(s) deleted\n", n)
		return nil
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", command)
	}
}

func seedDestinations(ctx context.Context, jobs discoveryin.IDiscoveryJobs, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var seeds []dto.DestinationSeedDto
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&seeds); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	result, err := jobs.SeedDestinations(ctx, seeds)
	if err != nil {
		return err
	}
	return printJSON(result)
}

func seedTemplates(ctx context.Context, jobs itineraryin.IItineraryJobs, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var seeds []itinerarydto.TemplateSeedDto
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&seeds); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	results, err := jobs.SeedTemplates(ctx, seeds)
	if err != nil {
		return err
	}
	if err := printJSON(results); err != nil {
		return err
	}
	drafts := 0
	for _, r := range results {
		if !r.Published {
			drafts++
		}
	}
	if drafts > 0 {
		fmt.Fprintf(os.Stderr, "%d template(s) kept as draft: see issues above\n", drafts)
	}
	return nil
}

func importPlaces(ctx context.Context, jobs discoveryin.IDiscoveryJobs, destination, path string) error {
	rows, parseErrors, err := readPlaceCSV(path)
	if err != nil {
		return err
	}
	result, err := jobs.ImportPlaces(ctx, destination, rows)
	if err != nil {
		return err
	}
	if len(parseErrors) > 0 {
		result.Errors = append(parseErrors, result.Errors...)
		result.Skipped += len(parseErrors)
	}
	if err := printJSON(result); err != nil {
		return err
	}
	if len(result.Errors) > 0 {
		return fmt.Errorf("%d row(s) skipped", len(result.Errors))
	}
	return nil
}

func seedTransport(ctx context.Context, jobs transportin.ITransportJobs, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var seed transportdto.TransportSeedDto
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&seed); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	result, err := jobs.SeedTransport(ctx, seed)
	if err != nil {
		return err
	}
	return printJSON(result)
}

func seedAreas(ctx context.Context, jobs stayin.IAccommodationJobs, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var seed accommodationdto.AccommodationSeedDto
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&seed); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	result, err := jobs.SeedAreas(ctx, seed)
	if err != nil {
		return err
	}
	return printJSON(result)
}

func syncPlaces(ctx context.Context, jobs discoveryin.IDiscoveryJobs, transportJobs transportin.ITransportJobs, stayJobs stayin.IAccommodationJobs, itineraryJobs itineraryin.IItineraryJobs, every time.Duration) error {
	runOnce := func() error {
		// Members' bank details (Epic 7) are personal data: delete them once expired (reads already skip them).
		if n, err := itineraryJobs.PurgePayouts(ctx); err != nil {
			return err
		} else if n > 0 {
			fmt.Printf("%d expired payout(s) deleted\n", n)
		}
		discovered, err := jobs.DiscoverPlaces(ctx, "", false)
		switch {
		case errors.Is(err, discoveryout.ErrNotConfigured):
			fmt.Fprintln(os.Stderr, "GOOGLE_PLACES_API_KEY is not set: skipping place discovery")
		case err != nil:
			return err
		default:
			if err := printJSON(discovered); err != nil {
				return err
			}
		}
		result, err := jobs.SyncGoogleSnapshots(ctx)
		if err != nil {
			return err
		}
		if err := printJSON(result); err != nil {
			return err
		}
		// Rental providers (Epic 3): re-discovered before their 30-day snapshots expire.
		providers, err := transportJobs.DiscoverProviders(ctx, "", false)
		if err != nil {
			return err
		}
		if providers.Enabled {
			if err := printJSON(providers); err != nil {
				return err
			}
		}
		// Places to stay (Epic 4): same refresh window.
		stays, err := stayJobs.DiscoverStays(ctx, "", false)
		if err != nil {
			return err
		}
		if stays.Enabled {
			return printJSON(stays)
		}
		return nil
	}
	if every <= 0 {
		return runOnce()
	}

	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if err := runOnce(); err != nil {
			fmt.Fprintln(os.Stderr, "sync failed:", err) // keep the worker alive; next tick retries
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
