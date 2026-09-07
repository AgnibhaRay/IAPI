package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/index"
)

func (s *Store) SampleIDByTag(ctx context.Context, tag string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.Pool.QueryRow(ctx, `SELECT id FROM sample_versions WHERE version_tag=$1`, tag).Scan(&id)
	return id, err
}

func (s *Store) OfficialCells(ctx context.Context, sampleID uuid.UUID) ([]domain.Cell, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT c.id, c.sample_version_id, c.route_id, c.source_id,
		       r.origin, r.dest, r.market, s.code, s.source_class,
		       c.lead_days, c.lead_policy, c.dow, c.cabin, c.trip_type, c.require_direct
		FROM sample_cells c
		JOIN routes r ON r.id = c.route_id
		JOIN sources s ON s.id = c.source_id
		WHERE c.sample_version_id=$1 AND c.lead_policy='OFFICIAL'`, sampleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Cell
	for rows.Next() {
		var c domain.Cell
		if err := rows.Scan(&c.ID, &c.SampleVersionID, &c.RouteID, &c.SourceID,
			&c.Origin, &c.Dest, &c.Market, &c.SourceCode, &c.SourceClass,
			&c.LeadDays, &c.LeadPolicy, &c.DOW, &c.Cabin, &c.TripType, &c.RequireDirect); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) LoadSnapshot(ctx context.Context, sampleID uuid.UUID, weightYear int) (index.Snapshot, error) {
	cells, err := s.OfficialCells(ctx, sampleID)
	if err != nil {
		return index.Snapshot{}, err
	}
	qrows, err := s.Pool.Query(ctx, `
		SELECT q.id, q.cell_id, q.collected_at, q.collection_date, q.all_in_cpi, q.status
		FROM quotes q
		JOIN sample_cells c ON c.id = q.cell_id
		WHERE c.sample_version_id=$1 AND q.status='ACCEPTED'`, sampleID)
	if err != nil {
		return index.Snapshot{}, err
	}
	defer qrows.Close()
	var quotes []domain.Quote
	for qrows.Next() {
		var q domain.Quote
		var colDate time.Time
		if err := qrows.Scan(&q.ID, &q.CellID, &q.CollectedAt, &colDate, &q.AllInCPI, &q.Status); err != nil {
			return index.Snapshot{}, err
		}
		q.CollectionDate = domain.CivilDate(colDate.In(domain.IST))
		quotes = append(quotes, q)
	}
	if err := qrows.Err(); err != nil {
		return index.Snapshot{}, err
	}

	wrows, err := s.Pool.Query(ctx, `
		SELECT w.route_id, w.weight_year, w.passengers, w.share, r.market
		FROM route_weights w
		JOIN routes r ON r.id = w.route_id
		WHERE w.weight_year=$1`, weightYear)
	if err != nil {
		return index.Snapshot{}, err
	}
	defer wrows.Close()
	var weights []domain.Weight
	for wrows.Next() {
		var w domain.Weight
		if err := wrows.Scan(&w.RouteID, &w.Year, &w.Passengers, &w.Share, &w.Market); err != nil {
			return index.Snapshot{}, err
		}
		weights = append(weights, w)
	}
	return index.Snapshot{Cells: cells, Quotes: quotes, Weights: weights}, wrows.Err()
}

func (s *Store) InTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) SaveCompile(ctx context.Context, sampleID uuid.UUID, weightYear int, freq string, period time.Time, res index.Result, notes string) error {
	return s.InTx(ctx, func(tx pgx.Tx) error {
		return s.SaveCompileTx(ctx, tx, sampleID, weightYear, freq, period, res, notes, "system")
	})
}

func (s *Store) SaveCompileTx(ctx context.Context, tx pgx.Tx, sampleID uuid.UUID, weightYear int, freq string, period time.Time, res index.Result, notes, actor string) error {
	cov, flag := 0.0, domain.QualityOK
	for _, p := range res.Points {
		if p.Code == domain.CodeDomestic || (freq == domain.FreqMonthly && p.Code == domain.CodeMonthly) {
			cov, flag = p.Coverage, p.Quality
		}
	}

	var runID uuid.UUID
	err := tx.QueryRow(ctx, `
		INSERT INTO compile_runs (sample_version_id, weight_year, period_date, frequency, started_at, finished_at, coverage_pct, quality_flag, notes)
		VALUES ($1,$2,$3,$4, now(), now(), $5,$6,$7) RETURNING id`,
		sampleID, weightYear, period, freq, cov, flag, notes).Scan(&runID)
	if err != nil {
		return err
	}

	pointIDs := map[string]uuid.UUID{}
	for _, p := range res.Points {
		if !includePoint(freq, p) {
			continue
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO index_points (compile_run_id, index_code, frequency, period_date, value, n_quotes, n_carried)
			VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			runID, p.Code, p.Frequency, p.Date, p.Value, p.NQuotes, p.NCarried).Scan(&id)
		if err != nil {
			return fmt.Errorf("index_points %s: %w", p.Code, err)
		}
		pointIDs[p.Code] = id
	}

	for _, c := range res.Contributions {
		pid, ok := pointIDs[c.Code]
		if !ok {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO index_contributions (index_point_id, route_id, source_class, elementary, weight_share, n_quotes, n_carried)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			pid, c.RouteID, c.SourceClass, c.Elementary, c.WeightShare, c.NQuotes, c.NCarried)
		if err != nil {
			return err
		}
	}
	for _, l := range res.Lineage {
		pid, ok := pointIDs[l.Code]
		if !ok || l.QuoteID == uuid.Nil {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO quote_lineage (index_point_id, quote_id, carried_forward)
			VALUES ($1,$2,$3)
			ON CONFLICT DO NOTHING`, pid, l.QuoteID, l.Carried)
		if err != nil {
			return err
		}
	}
	if actor == "" {
		actor = "system"
	}
	return AuditTx(ctx, tx, actor, "COMPILE_FINISHED", "compile_runs", runID, map[string]any{
		"frequency": freq, "period": domain.FormatDate(period), "notes": notes,
	})
}

type CompileBatch struct {
	Runs    [][]any
	Points  [][]any
	Contrib [][]any
	Lineage [][]any
}

func (b *CompileBatch) Add(sampleID uuid.UUID, weightYear int, freq string, period time.Time, res index.Result, notes string) {
	cov, flag := 0.0, domain.QualityOK
	for _, p := range res.Points {
		if p.Code == domain.CodeDomestic || (freq == domain.FreqMonthly && p.Code == domain.CodeMonthly) {
			cov, flag = p.Coverage, p.Quality
		}
	}
	runID := uuid.New()
	now := time.Now()
	b.Runs = append(b.Runs, []any{runID, sampleID, weightYear, period, freq, now, now, cov, flag, notes})
	pointIDs := map[string]uuid.UUID{}
	for _, p := range res.Points {
		if !includePoint(freq, p) {
			continue
		}
		id := uuid.New()
		pointIDs[p.Code] = id
		b.Points = append(b.Points, []any{id, runID, p.Code, p.Frequency, p.Date, p.Value, p.NQuotes, p.NCarried})
	}
	for _, c := range res.Contributions {
		pid, ok := pointIDs[c.Code]
		if !ok {
			continue
		}
		b.Contrib = append(b.Contrib, []any{uuid.New(), pid, c.RouteID, c.SourceClass, c.Elementary, c.WeightShare, c.NQuotes, c.NCarried})
	}
	for _, l := range res.Lineage {
		pid, ok := pointIDs[l.Code]
		if !ok || l.QuoteID == uuid.Nil {
			continue
		}
		b.Lineage = append(b.Lineage, []any{pid, l.QuoteID, l.Carried})
	}
}

func includePoint(freq string, p index.Point) bool {
	if p.Frequency != freq && !(freq == domain.FreqDaily && p.Frequency == domain.FreqDaily) {
		return false
	}
	if freq == domain.FreqMonthly && p.Code != domain.CodeMonthly {
		return false
	}
	if freq == domain.FreqDaily && p.Code == domain.CodeMonthly {
		return false
	}
	return true
}

func (s *Store) FlushCompileBatch(ctx context.Context, b *CompileBatch) error {
	if len(b.Runs) == 0 {
		return nil
	}
	_, err := s.Pool.CopyFrom(ctx, pgx.Identifier{"compile_runs"},
		[]string{"id", "sample_version_id", "weight_year", "period_date", "frequency", "started_at", "finished_at", "coverage_pct", "quality_flag", "notes"},
		pgx.CopyFromSlice(len(b.Runs), func(i int) ([]any, error) { return b.Runs[i], nil }))
	if err != nil {
		return fmt.Errorf("compile_runs copy: %w", err)
	}
	if len(b.Points) > 0 {
		_, err = s.Pool.CopyFrom(ctx, pgx.Identifier{"index_points"},
			[]string{"id", "compile_run_id", "index_code", "frequency", "period_date", "value", "n_quotes", "n_carried"},
			pgx.CopyFromSlice(len(b.Points), func(i int) ([]any, error) { return b.Points[i], nil }))
		if err != nil {
			return fmt.Errorf("index_points copy: %w", err)
		}
	}
	if len(b.Contrib) > 0 {
		_, err = s.Pool.CopyFrom(ctx, pgx.Identifier{"index_contributions"},
			[]string{"id", "index_point_id", "route_id", "source_class", "elementary", "weight_share", "n_quotes", "n_carried"},
			pgx.CopyFromSlice(len(b.Contrib), func(i int) ([]any, error) { return b.Contrib[i], nil }))
		if err != nil {
			return fmt.Errorf("index_contributions copy: %w", err)
		}
	}
	if len(b.Lineage) > 0 {
		_, err = s.Pool.CopyFrom(ctx, pgx.Identifier{"quote_lineage"},
			[]string{"index_point_id", "quote_id", "carried_forward"},
			pgx.CopyFromSlice(len(b.Lineage), func(i int) ([]any, error) { return b.Lineage[i], nil }))
		if err != nil {
			return fmt.Errorf("quote_lineage copy: %w", err)
		}
	}
	return s.Audit(ctx, "system", "COMPILE_FINISHED", "compile_runs", uuid.Nil, map[string]any{
		"n_runs": len(b.Runs), "batch": true,
	})
}

type IndexSeries struct {
	Code      string       `json:"code"`
	Frequency string       `json:"frequency"`
	BaseDate  string       `json:"base_date"`
	Points    []IndexPoint `json:"points"`
}

type IndexPoint struct {
	Date     string   `json:"date"`
	Value    float64  `json:"value"`
	MomPct   *float64 `json:"mom_pct"`
	YoyPct   *float64 `json:"yoy_pct"`
	NQuotes  int      `json:"n_quotes"`
	NCarried int      `json:"n_carried"`
	Quality  string   `json:"quality_flag,omitempty"`
	Coverage float64  `json:"coverage_pct,omitempty"`
}

func (s *Store) LatestPoints(ctx context.Context, code, freq, from, to string) ([]IndexPoint, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT DISTINCT ON (p.period_date)
			p.period_date, p.value, p.mom_pct, p.yoy_pct, p.n_quotes, p.n_carried, r.quality_flag, r.coverage_pct
		FROM index_points p
		JOIN compile_runs r ON r.id = p.compile_run_id
		WHERE p.index_code=$1 AND p.frequency=$2
		  AND p.period_date >= $3::date AND p.period_date <= $4::date
		ORDER BY p.period_date, r.started_at DESC`, code, freq, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []IndexPoint
	for rows.Next() {
		var p IndexPoint
		var d time.Time
		var mom, yoy *float64
		var qflag *string
		var cov *float64
		if err := rows.Scan(&d, &p.Value, &mom, &yoy, &p.NQuotes, &p.NCarried, &qflag, &cov); err != nil {
			return nil, err
		}
		p.Date = d.Format("2006-01-02")
		p.MomPct, p.YoyPct = mom, yoy
		if qflag != nil {
			p.Quality = *qflag
		}
		if cov != nil {
			p.Coverage = *cov
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type ContributionRow struct {
	Route       string  `json:"route"`
	Market      string  `json:"market"`
	Elementary  float64 `json:"elementary"`
	WeightShare float64 `json:"weight_share"`
	NQuotes     int     `json:"n_quotes"`
	NCarried    int     `json:"n_carried"`
}

func (s *Store) Contributions(ctx context.Context, code, date string) ([]ContributionRow, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT r.origin || '-' || r.dest, r.market, c.elementary, c.weight_share, c.n_quotes, c.n_carried
		FROM index_contributions c
		JOIN routes r ON r.id = c.route_id
		WHERE c.index_point_id = (
			SELECT p2.id FROM index_points p2
			JOIN compile_runs cr ON cr.id = p2.compile_run_id
			WHERE p2.index_code=$1 AND p2.period_date=$2::date AND p2.frequency='DAILY'
			ORDER BY cr.started_at DESC
			LIMIT 1
		)
		ORDER BY c.weight_share DESC`, code, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContributionRow
	for rows.Next() {
		var row ContributionRow
		if err := rows.Scan(&row.Route, &row.Market, &row.Elementary, &row.WeightShare, &row.NQuotes, &row.NCarried); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type LineageRow struct {
	QuoteID string  `json:"quote_id"`
	Route   string  `json:"route"`
	Source  string  `json:"source"`
	CPI     float64 `json:"all_in_cpi"`
	ConvFee float64 `json:"conv_fee"`
	Carried bool    `json:"carried_forward"`
	Date    string  `json:"collection_date"`
}

func (s *Store) Lineage(ctx context.Context, code, date string) ([]LineageRow, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT q.id::text, r.origin || '-' || r.dest, s.code, q.all_in_cpi, q.conv_fee, l.carried_forward, q.collection_date
		FROM quote_lineage l
		JOIN index_points p ON p.id = l.index_point_id
		JOIN compile_runs cr ON cr.id = p.compile_run_id
		JOIN quotes q ON q.id = l.quote_id
		JOIN sample_cells c ON c.id = q.cell_id
		JOIN routes r ON r.id = c.route_id
		JOIN sources s ON s.id = c.source_id
		WHERE p.id = (
			SELECT p2.id FROM index_points p2
			JOIN compile_runs cr ON cr.id = p2.compile_run_id
			WHERE p2.index_code=$1 AND p2.period_date=$2::date AND p2.frequency='DAILY'
			ORDER BY cr.started_at DESC
			LIMIT 1
		)`, code, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LineageRow
	for rows.Next() {
		var row LineageRow
		var d time.Time
		if err := rows.Scan(&row.QuoteID, &row.Route, &row.Source, &row.CPI, &row.ConvFee, &row.Carried, &d); err != nil {
			return nil, err
		}
		row.Date = d.Format("2006-01-02")
		out = append(out, row)
	}
	return out, rows.Err()
}

type QuoteRow struct {
	ID       string  `json:"id"`
	Route    string  `json:"route"`
	Source   string  `json:"source"`
	Date     string  `json:"collection_date"`
	CPI      float64 `json:"all_in_cpi"`
	ConvFee  float64 `json:"conv_fee"`
	Consumer float64 `json:"all_in_consumer"`
	Airline  string  `json:"airline_iata"`
	Flight   string  `json:"flight_key,omitempty"`
	Status   string  `json:"status"`
}

func (s *Store) Quotes(ctx context.Context, origin, dest, date, status string) ([]QuoteRow, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT q.id::text, r.origin || '-' || r.dest, s.code, q.collection_date,
		       q.all_in_cpi, q.conv_fee, q.all_in_consumer, coalesce(q.airline_iata,''),
		       coalesce(q.flight_key,''), q.status
		FROM quotes q
		JOIN sample_cells c ON c.id = q.cell_id
		JOIN routes r ON r.id = c.route_id
		JOIN sources s ON s.id = c.source_id
		WHERE ($1='' OR r.origin=$1) AND ($2='' OR r.dest=$2)
		  AND ($3='' OR q.collection_date=$3::date)
		  AND ($4='' OR q.status=$4)
		ORDER BY q.collection_date, r.origin, r.dest, s.code
		LIMIT 500`, origin, dest, date, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QuoteRow
	for rows.Next() {
		var row QuoteRow
		var d time.Time
		if err := rows.Scan(&row.ID, &row.Route, &row.Source, &d, &row.CPI, &row.ConvFee, &row.Consumer, &row.Airline, &row.Flight, &row.Status); err != nil {
			return nil, err
		}
		row.Date = d.Format("2006-01-02")
		out = append(out, row)
	}
	return out, rows.Err()
}

type SampleInfo struct {
	VersionTag string   `json:"version_tag"`
	Cells      int      `json:"cells"`
	Routes     []string `json:"routes"`
	Sources    []string `json:"sources"`
}

func (s *Store) CurrentSample(ctx context.Context, tag string) (SampleInfo, error) {
	var info SampleInfo
	info.VersionTag = tag
	err := s.Pool.QueryRow(ctx, `
		SELECT count(*) FROM sample_cells c
		JOIN sample_versions v ON v.id=c.sample_version_id
		WHERE v.version_tag=$1 AND c.lead_policy='OFFICIAL'`, tag).Scan(&info.Cells)
	if err != nil {
		return info, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT origin || '-' || dest FROM routes ORDER BY origin, dest`)
	if err != nil {
		return info, err
	}
	defer rows.Close()
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return info, err
		}
		info.Routes = append(info.Routes, r)
	}
	srows, err := s.Pool.Query(ctx, `SELECT code FROM sources ORDER BY code`)
	if err != nil {
		return info, err
	}
	defer srows.Close()
	for srows.Next() {
		var c string
		if err := srows.Scan(&c); err != nil {
			return info, err
		}
		info.Sources = append(info.Sources, c)
	}
	return info, nil
}

func (s *Store) CSVMonth(ctx context.Context, month string) ([]IndexPoint, string, error) {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, "", fmt.Errorf("month must be YYYY-MM")
	}
	from := t.Format("2006-01-02")
	to := t.AddDate(0, 1, -1).Format("2006-01-02")
	points, err := s.LatestPoints(ctx, domain.CodeMonthly, domain.FreqMonthly, from, to)
	if err != nil {
		return nil, "", err
	}
	if len(points) > 0 {
		return points, domain.QualityOK, nil
	}
	dailies, err := s.LatestPoints(ctx, domain.CodeDomestic, domain.FreqDaily, from, to)
	return dailies, "", err
}
