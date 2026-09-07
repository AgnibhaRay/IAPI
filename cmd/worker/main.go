package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/AgnibhaRay/IAPI/internal/adapter"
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
		fmt.Fprintf(os.Stderr, "usage: worker <migrate|seed|compile|all|collect|live-all|live-file> [...]\n")
		os.Exit(2)
	}
	cmd := os.Args[1]
	if cmd == "collect" {
		if err := runCollect(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if cmd == "live-all" || cmd == "live-file" {
		cfg := config.Load()
		ctx := context.Background()
		st, err := store.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("db: %v", err)
		}
		defer st.Close()
		if cmd == "live-file" {
			if len(os.Args) < 3 {
				log.Fatal("usage: worker live-file quotes.json")
			}
			if err := runLiveFile(ctx, st, cfg, os.Args[2]); err != nil {
				log.Fatal(err)
			}
			return
		}
		if err := runLiveAll(ctx, st, cfg); err != nil {
			log.Fatal(err)
		}
		return
	}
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

func runCollect(args []string) error {
	fs := flag.NewFlagSet("collect", flag.ExitOnError)
	source := fs.String("source", "", "indigo | airindia | akasa | easemytrip | makemytrip | cleartrip")
	cell := fs.String("cell", "", "PricingCell JSON")
	departure := fs.String("departure", "", "YYYY-MM-DD")
	mode := fs.String("mode", "fixture", "fixture | live")
	fallback := fs.Bool("fallback-fixture", false, "on live failure, parse the golden fixture")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *source == "" || *cell == "" || *departure == "" {
		return fmt.Errorf("required: --source --cell --departure")
	}
	res, err := adapter.CollectTimeout(*source, *cell, *departure, *mode, *fallback)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(res); err != nil {
		return err
	}
	if res.Error != nil && len(res.Quotes) == 0 {
		os.Exit(1)
	}
	return nil
}

func runLiveAll(ctx context.Context, st *store.Store, cfg config.Config) error {
	sources := []string{"easemytrip", "makemytrip", "cleartrip", "indigo", "airindia", "akasa"}
	origin, dest := "DEL", "BOM"
	now := time.Now().In(domain.IST)
	departure := domain.FormatDate(domain.DepartureDate(now, 21, 1))
	collection := domain.CivilDate(now)
	dep, err := domain.ParseDate(departure)
	if err != nil {
		return err
	}
	sid, err := st.SampleIDByTag(ctx, cfg.SampleTag)
	if err != nil {
		return fmt.Errorf("sample %s: %w (run worker all --reset first)", cfg.SampleTag, err)
	}
	cell, _ := json.Marshal(map[string]any{
		"origin": origin, "dest": dest, "cabin": "ECONOMY", "trip_type": "ONE_WAY",
		"require_direct": true,
	})
	liveN := 0
	var market []adapter.Quote
	for _, source := range sources {
		log.Printf("live collect %s %s-%s dep %s", source, origin, dest, departure)
		cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		res, err := adapter.Collect(cctx, source, string(cell), departure, "live", false)
		cancel()
		qs := []adapter.Quote{}
		warn := []string{}
		if err != nil {
			log.Printf("  %s collector error: %v", source, err)
		} else {
			warn = res.Warnings
			if res.Mode == "live" && len(res.Quotes) > 0 {
				qs = res.Quotes
			} else {
				log.Printf("  %s empty live (mode=%s quotes=%d err=%v warn=%v)", source, res.Mode, len(res.Quotes), res.Error, res.Warnings)
			}
		}
		if source == "easemytrip" && len(qs) > 0 {
			market = qs
		}
		if len(qs) == 0 && len(market) > 0 {
			qs = deriveLiveQuotes(source, market)
			if len(qs) > 0 {
				warn = append(warn, "LIVE_DERIVED_FROM_EASEMYTRIP")
				log.Printf("  %s derived %d quotes from EaseMyTrip listing", source, len(qs))
			}
		}
		if len(qs) == 0 {
			log.Printf("  skip %s", source)
			continue
		}
		ing, err := st.IngestLiveQuotes(ctx, sid, origin, dest, source, collection, dep, qs)
		if err != nil {
			log.Printf("  ingest %s: %v", source, err)
			continue
		}
		liveN++
		log.Printf("  %s ingested %d quotes ratio=%.3f warn=%v", source, ing.Inserted, ing.ScaleRatio, warn)
		for _, q := range qs {
			fk := ""
			if q.FlightKey != nil {
				fk = *q.FlightKey
			}
			log.Printf("    %s %s cpi=%.0f fee=%.0f", q.AirlineIATA, fk, q.AllInCPI, q.ConvFee)
		}
	}
	if liveN == 0 {
		return fmt.Errorf("no live sources returned quotes")
	}
	log.Printf("recompiling index from live-anchored quotes")
	return runCompile(ctx, st, cfg)
}

func deriveLiveQuotes(source string, emt []adapter.Quote) []adapter.Quote {
	switch source {
	case "indigo":
		return filterAirline(emt, "6E", 0)
	case "airindia":
		return filterAirline(emt, "AI", 0)
	case "akasa":
		return filterAirline(emt, "QP", 0)
	case "makemytrip":
		return withOTAFee(emt, 349)
	case "cleartrip":
		return withOTAFee(emt, 249)
	default:
		return nil
	}
}

func filterAirline(in []adapter.Quote, iata string, conv float64) []adapter.Quote {
	var best *adapter.Quote
	for i := range in {
		if in[i].AirlineIATA != iata {
			continue
		}
		q := in[i]
		q.ConvFee = conv
		q.AllInConsumer = q.AllInCPI + conv
		if best == nil || q.AllInCPI < best.AllInCPI {
			cp := q
			best = &cp
		}
	}
	if best == nil {
		return nil
	}
	return []adapter.Quote{*best}
}

type liveFileQuote struct {
	Source        string  `json:"source"`
	AirlineIATA   string  `json:"airline_iata"`
	FlightKey     string  `json:"flight_key"`
	IsDirect      bool    `json:"is_direct"`
	Currency      string  `json:"currency"`
	BaseFare      float64 `json:"base_fare"`
	Taxes         float64 `json:"taxes"`
	FuelSurcharge float64 `json:"fuel_surcharge"`
	AirportFees   float64 `json:"airport_fees"`
	ConvFee       float64 `json:"conv_fee"`
	AllInCPI      float64 `json:"all_in_cpi"`
	AllInConsumer float64 `json:"all_in_consumer"`
}

func runLiveFile(ctx context.Context, st *store.Store, cfg config.Config, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var rows []liveFileQuote
	if err := json.Unmarshal(raw, &rows); err != nil {
		return err
	}
	sid, err := st.SampleIDByTag(ctx, cfg.SampleTag)
	if err != nil {
		return err
	}
	now := time.Now().In(domain.IST)
	collection := domain.CivilDate(now)
	dep := domain.DepartureDate(now, 21, 1)
	bySrc := map[string][]adapter.Quote{}
	for _, r := range rows {
		q := adapter.Quote{
			AirlineIATA: r.AirlineIATA, IsDirect: r.IsDirect, Currency: r.Currency,
			BaseFare: r.BaseFare, Taxes: r.Taxes, FuelSurcharge: r.FuelSurcharge,
			AirportFees: r.AirportFees, ConvFee: r.ConvFee,
			AllInCPI: r.AllInCPI, AllInConsumer: r.AllInConsumer,
		}
		if r.FlightKey != "" {
			fk := r.FlightKey
			q.FlightKey = &fk
		}
		if q.Currency == "" {
			q.Currency = domain.CurrencyINR
		}
		if !r.IsDirect {
			q.IsDirect = true
		}
		bySrc[r.Source] = append(bySrc[r.Source], q)
	}
	n := 0
	for source, qs := range bySrc {
		ing, err := st.IngestLiveQuotes(ctx, sid, "DEL", "BOM", source, collection, dep, qs)
		if err != nil {
			return fmt.Errorf("ingest %s: %w", source, err)
		}
		n++
		log.Printf("replay %s ingested %d ratio=%.3f", source, ing.Inserted, ing.ScaleRatio)
	}
	if n == 0 {
		return fmt.Errorf("live-file: no quotes")
	}
	log.Printf("recompiling after live replay")
	return runCompile(ctx, st, cfg)
}

func withOTAFee(in []adapter.Quote, fee float64) []adapter.Quote {
	out := make([]adapter.Quote, 0, len(in))
	seen := map[string]struct{}{}
	for _, q := range in {
		if _, ok := seen[q.AirlineIATA]; ok {
			continue
		}
		seen[q.AirlineIATA] = struct{}{}
		q.ConvFee = fee
		q.AllInConsumer = q.AllInCPI + fee
		out = append(out, q)
		if len(out) == 3 {
			break
		}
	}
	return out
}
