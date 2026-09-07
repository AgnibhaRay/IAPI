package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/AgnibhaRay/IAPI/internal/adapter"
	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/normaliser"
)

type LiveIngest struct {
	CellID     uuid.UUID `json:"cell_id"`
	Inserted   int       `json:"inserted"`
	ScaleRatio float64   `json:"scale_ratio,omitempty"`
}

// IngestLiveQuotes replaces today's fixture quotes for one official cell with live
// fares and scales that cell's history so the published series sits on live levels.
func (s *Store) IngestLiveQuotes(ctx context.Context, sampleID uuid.UUID, origin, dest, source string, collection, departure time.Time, quotes []adapter.Quote) (LiveIngest, error) {
	var out LiveIngest
	if len(quotes) == 0 {
		return out, fmt.Errorf("no live quotes")
	}
	collection = domain.CivilDate(collection)
	departure = domain.CivilDate(departure)

	err := s.InTx(ctx, func(tx pgx.Tx) error {
		var cellID uuid.UUID
		err := tx.QueryRow(ctx, `
			SELECT c.id
			FROM sample_cells c
			JOIN routes r ON r.id = c.route_id
			JOIN sources s ON s.id = c.source_id
			WHERE c.sample_version_id=$1 AND r.origin=$2 AND r.dest=$3
			  AND s.code=$4 AND c.lead_policy='OFFICIAL'
			ORDER BY c.dow
			LIMIT 1`, sampleID, origin, dest, source).Scan(&cellID)
		if err != nil {
			return fmt.Errorf("cell %s %s-%s: %w", source, origin, dest, err)
		}
		out.CellID = cellID

		var oldAvg float64
		_ = tx.QueryRow(ctx, `
			SELECT COALESCE(AVG(all_in_cpi),0) FROM quotes
			WHERE cell_id=$1 AND collection_date=$2 AND status='ACCEPTED'`,
			cellID, collection).Scan(&oldAvg)

		var runID uuid.UUID
		err = tx.QueryRow(ctx, `
			INSERT INTO collect_runs (sample_version_id, triggered_by, started_at, finished_at, status)
			VALUES ($1,'live', now(), now(), 'SUCCESS') RETURNING id`, sampleID).Scan(&runID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			DELETE FROM quote_lineage
			WHERE quote_id IN (SELECT id FROM quotes WHERE cell_id=$1 AND collection_date=$2)`,
			cellID, collection)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM quotes WHERE cell_id=$1 AND collection_date=$2`, cellID, collection)
		if err != nil {
			return err
		}

		now := time.Now().In(domain.IST)
		var liveSum float64
		for i, raw := range quotes {
			q := domain.Quote{
				CellID:         cellID,
				CollectedAt:    now.Add(time.Duration(i) * time.Millisecond),
				CollectionDate: collection,
				DepartureDate:  departure,
				AirlineIATA:    raw.AirlineIATA,
				IsDirect:       raw.IsDirect,
				Currency:       raw.Currency,
				BaseFare:       raw.BaseFare,
				Taxes:          raw.Taxes,
				FuelSurcharge:  raw.FuelSurcharge,
				AirportFees:    raw.AirportFees,
				ConvFee:        raw.ConvFee,
				Status:         domain.StatusAccepted,
			}
			if q.Currency == "" {
				q.Currency = domain.CurrencyINR
			}
			if err := normaliser.Apply(&q); err != nil {
				return err
			}
			liveSum += q.AllInCPI
			sum := sha256.Sum256([]byte(fmt.Sprintf("live:%s:%s:%d:%.2f", source, domain.FormatDate(collection), i, q.AllInCPI)))
			hash := hex.EncodeToString(sum[:])
			var rawID uuid.UUID
			err := tx.QueryRow(ctx, `
				INSERT INTO raw_payloads (collect_run_id, cell_id, collected_at, content_type, sha256)
				VALUES ($1,$2,$3,'live-json',$4) RETURNING id`, runID, cellID, q.CollectedAt, hash).Scan(&rawID)
			if err != nil {
				return err
			}
			var flight any
			if raw.FlightKey != nil && *raw.FlightKey != "" {
				flight = *raw.FlightKey
			}
			var brand any
			if raw.FareBrand != nil && *raw.FareBrand != "" {
				brand = *raw.FareBrand
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO quotes (
					collect_run_id, cell_id, raw_payload_id, collected_at, collection_date, departure_date,
					airline_iata, flight_key, is_direct, currency, base_fare, taxes, fuel_surcharge, airport_fees,
					conv_fee, all_in_cpi, all_in_consumer, fare_brand, status)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,'ACCEPTED')`,
				runID, cellID, rawID, q.CollectedAt, q.CollectionDate, q.DepartureDate,
				q.AirlineIATA, flight, q.IsDirect, q.Currency, q.BaseFare, q.Taxes, q.FuelSurcharge, q.AirportFees,
				q.ConvFee, q.AllInCPI, q.AllInConsumer, brand)
			if err != nil {
				return err
			}
			out.Inserted++
		}

		if out.Inserted == 0 || oldAvg <= 0 {
			return nil
		}
		ratio := (liveSum / float64(out.Inserted)) / oldAvg
		if ratio < 0.3 || ratio > 3.5 {
			return nil
		}
		out.ScaleRatio = ratio
		_, err = tx.Exec(ctx, `
			UPDATE quotes SET
				base_fare = round(base_fare * $3, 2),
				taxes = round(taxes * $3, 2),
				fuel_surcharge = round(fuel_surcharge * $3, 2),
				airport_fees = round(airport_fees * $3, 2),
				conv_fee = round(conv_fee * $3, 2),
				all_in_cpi = round(all_in_cpi * $3, 2),
				all_in_consumer = round(all_in_consumer * $3, 2)
			WHERE cell_id=$1 AND collection_date <> $2 AND status='ACCEPTED'`,
			cellID, collection, ratio)
		return err
	})
	return out, err
}
