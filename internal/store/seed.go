package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/fixture"
	"github.com/AgnibhaRay/IAPI/internal/normaliser"
	"github.com/AgnibhaRay/IAPI/internal/sample"
)

func (s *Store) ResetTransactional(ctx context.Context) error {
	_, err := s.Pool.Exec(ctx, `
		TRUNCATE quote_lineage, index_contributions, index_points, compile_runs,
		         quotes, raw_payloads, collect_runs, route_weights, sample_cells,
		         sample_versions, routes, sources, event_calendar, audit_log
		RESTART IDENTITY CASCADE`)
	return err
}

func (s *Store) Seed(ctx context.Context, f sample.File, weightYear int) (uuid.UUID, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	srcIDs := map[string]uuid.UUID{}
	for _, src := range f.Sources {
		id := uuid.New()
		_, err := tx.Exec(ctx, `
			INSERT INTO sources (id, code, display_name, source_class, adapter_key)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (code) DO UPDATE SET display_name=EXCLUDED.display_name, source_class=EXCLUDED.source_class, adapter_key=EXCLUDED.adapter_key
			RETURNING id`, id, src.Code, src.DisplayName, src.Class, src.AdapterKey)
		if err != nil {
			return uuid.Nil, fmt.Errorf("source %s: %w", src.Code, err)
		}
		var existing uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM sources WHERE code=$1`, src.Code).Scan(&existing); err != nil {
			return uuid.Nil, err
		}
		srcIDs[src.Code] = existing
	}

	type routeRow struct {
		id     uuid.UUID
		r      sample.FileRoute
		market string
	}
	var routes []routeRow
	domPass, intlPass := int64(0), int64(0)
	for _, r := range f.Routes {
		if r.Market == domain.MarketDomestic {
			domPass += r.Passengers
		} else {
			intlPass += r.Passengers
		}
	}
	routeIDs := map[string]uuid.UUID{}
	for _, r := range f.Routes {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO routes (origin, dest, market) VALUES ($1,$2,$3)
			ON CONFLICT (origin, dest) DO UPDATE SET market=EXCLUDED.market
			RETURNING id`, r.Origin, r.Dest, r.Market).Scan(&id)
		if err != nil {
			return uuid.Nil, err
		}
		routeIDs[r.Origin+r.Dest] = id
		routes = append(routes, routeRow{id: id, r: r, market: r.Market})
		total := domPass
		if r.Market == domain.MarketInternational {
			total = intlPass
		}
		share := float64(r.Passengers) / float64(total)
		_, err = tx.Exec(ctx, `
			INSERT INTO route_weights (route_id, weight_year, passengers, share)
			VALUES ($1,$2,$3,$4)
			ON CONFLICT (route_id, weight_year) DO UPDATE SET passengers=EXCLUDED.passengers, share=EXCLUDED.share`,
			id, weightYear, r.Passengers, share)
		if err != nil {
			return uuid.Nil, err
		}
	}

	eff, err := domain.ParseDate(f.EffectiveFrom)
	if err != nil {
		return uuid.Nil, err
	}
	var sampleID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO sample_versions (version_tag, effective_from, notes)
		VALUES ($1,$2,$3)
		ON CONFLICT (version_tag) DO UPDATE SET notes=EXCLUDED.notes
		RETURNING id`, f.VersionTag, eff, f.Notes).Scan(&sampleID)
	if err != nil {
		return uuid.Nil, err
	}

	leadFor := sample.ExpandCells(f)
	for _, rr := range routes {
		lead := leadFor(rr.r.Market)
		for _, src := range f.Sources {
			for _, dow := range rr.r.DOW {
				_, err := tx.Exec(ctx, `
					INSERT INTO sample_cells (
						sample_version_id, route_id, source_id, lead_days, lead_policy, dow,
						cabin, trip_type, require_direct)
					VALUES ($1,$2,$3,$4,'OFFICIAL',$5,'ECONOMY','ONE_WAY',$6)
					ON CONFLICT (sample_version_id, route_id, source_id, lead_days, dow) DO NOTHING`,
					sampleID, rr.id, srcIDs[src.Code], lead, dow, rr.r.Direct)
				if err != nil {
					return uuid.Nil, err
				}
			}
		}
	}

	for _, ev := range []struct {
		d, tag, note string
	}{
		{"2026-08-15", "INDEPENDENCE_DAY", "Domestic demand bump"},
		{"2026-09-14", "ONAM", "South-India festive demand"},
		{"2026-10-20", "DUSSEHRA", "Navratri/Dussehra travel"},
		{"2026-11-08", "DIWALI", "Synthetic spike window"},
	} {
		_, _ = tx.Exec(ctx, `INSERT INTO event_calendar (date, tag, note) VALUES ($1,$2,$3)`,
			mustDate(ev.d), ev.tag, ev.note)
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return sampleID, nil
}

func (s *Store) SeedQuotes(ctx context.Context, sampleID uuid.UUID) error {
	cells, err := s.OfficialCells(ctx, sampleID)
	if err != nil {
		return err
	}
	from, to := fixture.SeedRange()

	var runID uuid.UUID
	err = s.Pool.QueryRow(ctx, `
		INSERT INTO collect_runs (sample_version_id, triggered_by, started_at, status)
		VALUES ($1,'seed', now(), 'RUNNING') RETURNING id`, sampleID).Scan(&runID)
	if err != nil {
		return err
	}

	rawRows := make([][]any, 0, 8000)
	quoteRows := make([][]any, 0, 8000)
	for d := from; !d.After(to); d = domain.AddDays(d, 1) {
		for _, c := range cells {
			base, taxes, fuel, airport, conv, _, _ := fixture.Price(c.Origin, c.Dest, c.SourceCode, d)
			q := domain.Quote{
				CellID:         c.ID,
				CollectedAt:    d.Add(8 * time.Hour),
				CollectionDate: d,
				DepartureDate:  domain.DepartureDate(d, c.LeadDays, c.DOW),
				AirlineIATA:    fixture.AirlineIATA(c.SourceCode),
				IsDirect:       true,
				Currency:       domain.CurrencyINR,
				BaseFare:       base,
				Taxes:          taxes,
				FuelSurcharge:  fuel,
				AirportFees:    airport,
				ConvFee:        conv,
				Status:         domain.StatusAccepted,
			}
			if err := normaliser.Apply(&q); err != nil {
				return err
			}
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s%s%s%.2f", domain.FormatDate(d), c.Origin, c.Dest, q.AllInCPI)))
			hash := hex.EncodeToString(sum[:])
			rawID := uuid.New()
			rawRows = append(rawRows, []any{rawID, runID, c.ID, q.CollectedAt, "fixture", hash})
			quoteRows = append(quoteRows, []any{
				uuid.New(), runID, c.ID, rawID, q.CollectedAt, q.CollectionDate, q.DepartureDate,
				q.AirlineIATA, q.IsDirect, q.Currency, q.BaseFare, q.Taxes, q.FuelSurcharge, q.AirportFees,
				q.ConvFee, q.AllInCPI, q.AllInConsumer, "ACCEPTED",
			})
		}
	}

	log.Printf("copying %d fixture quotes", len(quoteRows))
	_, err = s.Pool.CopyFrom(ctx, pgx.Identifier{"raw_payloads"},
		[]string{"id", "collect_run_id", "cell_id", "collected_at", "content_type", "sha256"},
		pgx.CopyFromSlice(len(rawRows), func(i int) ([]any, error) { return rawRows[i], nil }))
	if err != nil {
		return fmt.Errorf("raw_payloads copy: %w", err)
	}
	_, err = s.Pool.CopyFrom(ctx, pgx.Identifier{"quotes"},
		[]string{
			"id", "collect_run_id", "cell_id", "raw_payload_id", "collected_at", "collection_date", "departure_date",
			"airline_iata", "is_direct", "currency", "base_fare", "taxes", "fuel_surcharge", "airport_fees",
			"conv_fee", "all_in_cpi", "all_in_consumer", "status",
		},
		pgx.CopyFromSlice(len(quoteRows), func(i int) ([]any, error) { return quoteRows[i], nil }))
	if err != nil {
		return fmt.Errorf("quotes copy: %w", err)
	}

	_, err = s.Pool.Exec(ctx, `UPDATE collect_runs SET status='SUCCESS', finished_at=now() WHERE id=$1`, runID)
	return err
}

func mustDate(s string) time.Time {
	t, _ := domain.ParseDate(s)
	return t
}
