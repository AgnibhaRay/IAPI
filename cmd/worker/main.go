package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/AgnibhaRay/IAPI/internal/config"
	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/fixture"
	"github.com/AgnibhaRay/IAPI/internal/index"
	"github.com/AgnibhaRay/IAPI/internal/sample"
	"github.com/AgnibhaRay/IAPI/internal/store"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: worker <migrate|seed|compile|all> [--reset]\n")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	reset := fs.Bool("reset", false, "truncate transactional tables before seed")
	_ = fs.Parse(os.Args[2:])

	cfg := config.Load()
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer st.Close()

	switch cmd {
	case "migrate":
		if err := st.Migrate(cfg.MigrationsDir); err != nil {
			log.Fatal(err)
		}
		log.Print("migrated")
	case "seed":
		if err := runSeed(ctx, st, cfg, *reset); err != nil {
			log.Fatal(err)
		}
	case "compile":
		if err := runCompile(ctx, st, cfg); err != nil {
			log.Fatal(err)
		}
	case "all":
		if err := st.Migrate(cfg.MigrationsDir); err != nil {
			log.Fatal(err)
		}
		if err := runSeed(ctx, st, cfg, *reset); err != nil {
			log.Fatal(err)
		}
		if err := runCompile(ctx, st, cfg); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown command %q", cmd)
	}
}

func runSeed(ctx context.Context, st *store.Store, cfg config.Config, reset bool) error {
	if err := st.Migrate(cfg.MigrationsDir); err != nil {
		return err
	}
	if reset {
		if err := st.ResetTransactional(ctx); err != nil {
			return err
		}
		log.Print("reset tables")
	}
	f, err := sample.Load(cfg.SamplePath)
	if err != nil {
		return err
	}
	id, err := st.Seed(ctx, f, cfg.WeightYear)
	if err != nil {
		return err
	}
	log.Printf("sample %s (%s)", f.VersionTag, id)
	if err := st.SeedQuotes(ctx, id); err != nil {
		return err
	}
	from, to := fixture.SeedRange()
	log.Printf("seeded quotes %s → %s", domain.FormatDate(from), domain.FormatDate(to))
	return nil
}

func runCompile(ctx context.Context, st *store.Store, cfg config.Config) error {
	id, err := st.SampleIDByTag(ctx, cfg.SampleTag)
	if err != nil {
		return fmt.Errorf("sample %s: %w", cfg.SampleTag, err)
	}
	snap, err := st.LoadSnapshot(ctx, id, cfg.WeightYear)
	if err != nil {
		return err
	}
	from, to := fixture.SeedRange()
	var dailies []index.Point
	n := 0
	batch := &store.CompileBatch{}
	for d := from; !d.After(to); d = domain.AddDays(d, 1) {
		res := index.Compile(snap, d, cfg.BaseDate, cfg.CarryForwardDays)
		batch.Add(id, cfg.WeightYear, domain.FreqDaily, d, res, "v1 seed compile")
		dailies = append(dailies, res.Points...)
		n++
		if n%30 == 0 {
			log.Printf("compiled through %s", domain.FormatDate(d))
		}
	}
	cur := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, domain.IST)
	end := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, domain.IST)
	for !cur.After(end) {
		if p, ok := index.MonthlyAverage(dailies, cur); ok {
			res := index.Result{Points: []index.Point{p}}
			batch.Add(id, cfg.WeightYear, domain.FreqMonthly, p.Date, res, "v1 monthly")
			log.Printf("AAPI-M %s = %.4f", domain.FormatDate(p.Date), p.Value)
		}
		cur = cur.AddDate(0, 1, 0)
	}
	log.Printf("writing %d compile runs", len(batch.Runs))
	if err := st.FlushCompileBatch(ctx, batch); err != nil {
		return err
	}
	log.Printf("compile done (%d days)", n)
	return nil
}
