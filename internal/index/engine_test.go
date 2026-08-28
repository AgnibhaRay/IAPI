package index

import (
	"math"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AgnibhaRay/IAPI/internal/domain"
)

func TestJevonsTwoCells(t *testing.T) {
	r := uuid.New()
	c1, c2 := uuid.New(), uuid.New()
	src := uuid.New()
	base, _ := domain.ParseDate("2026-06-01")
	tgt, _ := domain.ParseDate("2026-07-01")
	snap := Snapshot{
		Cells: []domain.Cell{
			official(c1, r, src, domain.MarketDomestic, domain.SourceAirline),
			official(c2, r, src, domain.MarketDomestic, domain.SourceAirline),
		},
		Quotes: []domain.Quote{
			q(c1, base, 100), q(c2, base, 100),
			q(c1, tgt, 110), q(c2, tgt, 121),
		},
		Weights: []domain.Weight{{RouteID: r, Share: 1, Market: domain.MarketDomestic}},
	}
	res := Compile(snap, tgt, base, 7)
	p := mustPoint(t, res, domain.CodeAirline)
	want := 100 * math.Sqrt(1.1*1.21)
	if math.Abs(p.Value-want) > 0.01 {
		t.Fatalf("Jevons=%v want %v", p.Value, want)
	}
}

func TestLaspeyresRenorm(t *testing.T) {
	r1, r2 := uuid.New(), uuid.New()
	c1, c2 := uuid.New(), uuid.New()
	src := uuid.New()
	base, _ := domain.ParseDate("2026-06-01")
	tgt, _ := domain.ParseDate("2026-07-01")
	snap := Snapshot{
		Cells: []domain.Cell{
			official(c1, r1, src, domain.MarketDomestic, domain.SourceAirline),
			official(c2, r2, src, domain.MarketDomestic, domain.SourceAirline),
		},
		Quotes: []domain.Quote{
			q(c1, base, 100), q(c1, tgt, 120),
			q(c2, base, 100),
			// r2 missing on target → dropped, remaining weight renormalised
		},
		Weights: []domain.Weight{
			{RouteID: r1, Share: 0.5, Market: domain.MarketDomestic},
			{RouteID: r2, Share: 0.5, Market: domain.MarketDomestic},
		},
	}
	res := Compile(snap, tgt, base, 7)
	p := mustPoint(t, res, domain.CodeAirline)
	if math.Abs(p.Value-120) > 0.01 {
		t.Fatalf("renorm Laspeyres=%v want 120 (only observed route)", p.Value)
	}
	if p.DroppedW < 0.49 {
		t.Fatalf("dropped weight share=%v want ~0.5", p.DroppedW)
	}
	if p.Quality != domain.QualityLowCoverage {
		t.Fatalf("quality=%s want LOW_COVERAGE", p.Quality)
	}
}

func TestCarryForwardCap(t *testing.T) {
	r, c, src := uuid.New(), uuid.New(), uuid.New()
	base, _ := domain.ParseDate("2026-06-01")
	d0 := base
	snap := Snapshot{
		Cells:   []domain.Cell{official(c, r, src, domain.MarketDomestic, domain.SourceAirline)},
		Quotes:  []domain.Quote{q(c, d0, 100)},
		Weights: []domain.Weight{{RouteID: r, Share: 1, Market: domain.MarketDomestic}},
	}
	day7 := domain.AddDays(d0, 7)
	res7 := Compile(snap, day7, base, 7)
	if _, ok := point(res7, domain.CodeAirline); !ok {
		t.Fatal("day 7 should carry-forward")
	}
	day8 := domain.AddDays(d0, 8)
	res8 := Compile(snap, day8, base, 7)
	if _, ok := point(res8, domain.CodeAirline); ok {
		t.Fatal("day 8 should exclude the cell (carry cap)")
	}
}

func TestLineage(t *testing.T) {
	r, c, src := uuid.New(), uuid.New(), uuid.New()
	base, _ := domain.ParseDate("2026-06-01")
	tgt, _ := domain.ParseDate("2026-06-02")
	id0, id1 := uuid.New(), uuid.New()
	q0 := q(c, base, 100)
	q0.ID = id0
	q1 := q(c, tgt, 110)
	q1.ID = id1
	snap := Snapshot{
		Cells:   []domain.Cell{official(c, r, src, domain.MarketDomestic, domain.SourceAirline)},
		Quotes:  []domain.Quote{q0, q1},
		Weights: []domain.Weight{{RouteID: r, Share: 1, Market: domain.MarketDomestic}},
	}
	res := Compile(snap, tgt, base, 7)
	seen := map[uuid.UUID]bool{}
	for _, l := range res.Lineage {
		if l.Code == domain.CodeAirline {
			seen[l.QuoteID] = true
		}
	}
	if !seen[id1] {
		t.Fatal("lineage missing target quote")
	}
}

func official(cell, route, src uuid.UUID, market, class string) domain.Cell {
	return domain.Cell{
		ID: cell, RouteID: route, SourceID: src,
		Market: market, SourceClass: class,
		LeadPolicy: domain.LeadOfficial, LeadDays: 21, DOW: 1,
		Cabin: domain.CabinEconomy, TripType: domain.TripOneWay,
	}
}

func q(cell uuid.UUID, day time.Time, cpi float64) domain.Quote {
	return domain.Quote{
		ID:             uuid.New(),
		CellID:         cell,
		CollectionDate: day,
		CollectedAt:    day.Add(2 * time.Hour),
		AllInCPI:       cpi,
		Status:         domain.StatusAccepted,
	}
}

func point(res Result, code string) (Point, bool) {
	for _, p := range res.Points {
		if p.Code == code {
			return p, true
		}
	}
	return Point{}, false
}

func mustPoint(t *testing.T, res Result, code string) Point {
	t.Helper()
	p, ok := point(res, code)
	if !ok {
		t.Fatalf("missing point %s (have %d)", code, len(res.Points))
	}
	return p
}
