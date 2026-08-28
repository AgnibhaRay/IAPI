package index

import (
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/AgnibhaRay/IAPI/internal/domain"
)

const (
	DefaultCarryDays  = 7
	CoverageWarnPct   = 85.0
	DroppedWeightWarn = 0.15
)

type Snapshot struct {
	Cells   []domain.Cell
	Quotes  []domain.Quote
	Weights []domain.Weight
}

type Point struct {
	Code      string
	Frequency string
	Date      time.Time
	Value     float64
	NQuotes   int
	NCarried  int
	Coverage  float64
	Quality   string
	DroppedW  float64
}

type Contribution struct {
	Code        string
	RouteID     uuid.UUID
	SourceClass string
	Elementary  float64
	WeightShare float64
	NQuotes     int
	NCarried    int
}

type Lineage struct {
	Code    string
	QuoteID uuid.UUID
	Carried bool
}

type Result struct {
	Points        []Point
	Contributions []Contribution
	Lineage       []Lineage
}

type usedQuote struct {
	q       domain.Quote
	carried bool
}

func Compile(snap Snapshot, target, base time.Time, carryDays int) Result {
	target = domain.CivilDate(target)
	base = domain.CivilDate(base)
	if carryDays <= 0 {
		carryDays = DefaultCarryDays
	}

	byCell := indexQuotes(snap.Quotes)
	weightByRoute := map[uuid.UUID]domain.Weight{}
	for _, w := range snap.Weights {
		weightByRoute[w.RouteID] = w
	}

	official := make([]domain.Cell, 0, len(snap.Cells))
	for _, c := range snap.Cells {
		if c.LeadPolicy == domain.LeadOfficial {
			official = append(official, c)
		}
	}

	airD := jevonsByRoute(official, byCell, target, base, carryDays, domain.MarketDomestic, domain.SourceAirline)
	otaD := jevonsByRoute(official, byCell, target, base, carryDays, domain.MarketDomestic, domain.SourceOTA)
	combD := combineRoutes(airD, otaD)
	airI := jevonsByRoute(official, byCell, target, base, carryDays, domain.MarketInternational, domain.SourceAirline)
	otaI := jevonsByRoute(official, byCell, target, base, carryDays, domain.MarketInternational, domain.SourceOTA)
	combI := combineRoutes(airI, otaI)

	var res Result
	addLaspeyres(&res, domain.CodeAirline, airD, weightByRoute, domain.MarketDomestic, target, coverage(official, byCell, target, carryDays, domain.MarketDomestic, domain.SourceAirline))
	addLaspeyres(&res, domain.CodeOTA, otaD, weightByRoute, domain.MarketDomestic, target, coverage(official, byCell, target, carryDays, domain.MarketDomestic, domain.SourceOTA))
	addLaspeyres(&res, domain.CodeDomestic, combD, weightByRoute, domain.MarketDomestic, target, coverage(official, byCell, target, carryDays, domain.MarketDomestic, ""))
	addLaspeyres(&res, domain.CodeInternational, combI, weightByRoute, domain.MarketInternational, target, coverage(official, byCell, target, carryDays, domain.MarketInternational, ""))

	var airV, otaV float64
	var hasAir, hasOTA bool
	for _, p := range res.Points {
		if p.Code == domain.CodeAirline {
			airV, hasAir = p.Value, true
		}
		if p.Code == domain.CodeOTA {
			otaV, hasOTA = p.Value, true
		}
	}
	if hasAir && hasOTA && airV > 0 {
		res.Points = append(res.Points, Point{
			Code:      domain.CodeSpread,
			Frequency: domain.FreqDaily,
			Date:      target,
			Value:     100 * otaV / airV,
			Quality:   domain.QualityOK,
			Coverage:  100,
		})
	}
	return res
}

type routeElem struct {
	index    float64
	nQuotes  int
	nCarried int
	quotes   []usedQuote
	ok       bool
}

func jevonsByRoute(cells []domain.Cell, byCell map[uuid.UUID][]domain.Quote, target, base time.Time, carry int, market, class string) map[uuid.UUID]routeElem {
	grouped := map[uuid.UUID][]domain.Cell{}
	for _, c := range cells {
		if c.Market != market {
			continue
		}
		if class != "" && c.SourceClass != class {
			continue
		}
		grouped[c.RouteID] = append(grouped[c.RouteID], c)
	}
	out := map[uuid.UUID]routeElem{}
	for rid, cs := range grouped {
		var rel []float64
		var nQ, nC int
		var used []usedQuote
		for _, c := range cs {
			pt, okT, carT := quoteFor(byCell[c.ID], target, carry)
			p0, ok0, _ := quoteFor(byCell[c.ID], base, carry)
			if !okT || !ok0 || p0.AllInCPI <= 0 {
				continue
			}
			rel = append(rel, pt.AllInCPI/p0.AllInCPI)
			nQ++
			if carT {
				nC++
			}
			used = append(used, usedQuote{q: pt, carried: carT})
		}
		if len(rel) == 0 {
			continue
		}
		out[rid] = routeElem{index: 100 * geoMean(rel), nQuotes: nQ, nCarried: nC, quotes: used, ok: true}
	}
	return out
}

func combineRoutes(a, b map[uuid.UUID]routeElem) map[uuid.UUID]routeElem {
	ids := map[uuid.UUID]struct{}{}
	for id := range a {
		ids[id] = struct{}{}
	}
	for id := range b {
		ids[id] = struct{}{}
	}
	out := map[uuid.UUID]routeElem{}
	for id := range ids {
		ea, ha := a[id]
		eb, hb := b[id]
		switch {
		case ha && hb:
			out[id] = routeElem{
				index:    geoMean([]float64{ea.index, eb.index}),
				nQuotes:  ea.nQuotes + eb.nQuotes,
				nCarried: ea.nCarried + eb.nCarried,
				quotes:   append(append([]usedQuote{}, ea.quotes...), eb.quotes...),
				ok:       true,
			}
		case ha:
			out[id] = ea
		case hb:
			out[id] = eb
		}
	}
	return out
}

func addLaspeyres(res *Result, code string, elems map[uuid.UUID]routeElem, weights map[uuid.UUID]domain.Weight, market string, date time.Time, cov float64) {
	var num, den, totalW, droppedW float64
	var nQ, nC int
	var contrib []Contribution
	var lin []Lineage
	for rid, w := range weights {
		if w.Market != market {
			continue
		}
		totalW += w.Share
		el, ok := elems[rid]
		if !ok {
			droppedW += w.Share
			continue
		}
		num += w.Share * el.index
		den += w.Share
		nQ += el.nQuotes
		nC += el.nCarried
		contrib = append(contrib, Contribution{
			Code:        code,
			RouteID:     rid,
			Elementary:  el.index,
			WeightShare: w.Share,
			NQuotes:     el.nQuotes,
			NCarried:    el.nCarried,
		})
		for _, u := range el.quotes {
			lin = append(lin, Lineage{Code: code, QuoteID: u.q.ID, Carried: u.carried})
		}
	}
	if den == 0 {
		return
	}
	// Renormalise: weighted average over observed routes only.
	val := num / den
	droppedShare := 0.0
	if totalW > 0 {
		droppedShare = droppedW / totalW
	}
	qflag := domain.QualityOK
	if cov < CoverageWarnPct || droppedShare > DroppedWeightWarn {
		qflag = domain.QualityLowCoverage
	}
	res.Points = append(res.Points, Point{
		Code:      code,
		Frequency: domain.FreqDaily,
		Date:      date,
		Value:     val,
		NQuotes:   nQ,
		NCarried:  nC,
		Coverage:  cov,
		Quality:   qflag,
		DroppedW:  droppedShare,
	})
	res.Contributions = append(res.Contributions, contrib...)
	res.Lineage = append(res.Lineage, lin...)
}

func coverage(cells []domain.Cell, byCell map[uuid.UUID][]domain.Quote, t time.Time, carry int, market, class string) float64 {
	var n, okN int
	for _, c := range cells {
		if c.Market != market {
			continue
		}
		if class != "" && c.SourceClass != class {
			continue
		}
		n++
		if _, ok, _ := quoteFor(byCell[c.ID], t, carry); ok {
			okN++
		}
	}
	if n == 0 {
		return 0
	}
	return 100 * float64(okN) / float64(n)
}

func indexQuotes(qs []domain.Quote) map[uuid.UUID][]domain.Quote {
	m := map[uuid.UUID][]domain.Quote{}
	for _, q := range qs {
		if q.Status != "" && q.Status != domain.StatusAccepted {
			continue
		}
		m[q.CellID] = append(m[q.CellID], q)
	}
	return m
}

func quoteFor(qs []domain.Quote, t time.Time, carryDays int) (domain.Quote, bool, bool) {
	t = domain.CivilDate(t)
	var onT *domain.Quote
	var before *domain.Quote
	for i := range qs {
		q := &qs[i]
		d := domain.CivilDate(q.CollectionDate)
		if d.After(t) {
			continue
		}
		if d.Equal(t) {
			if onT == nil || q.CollectedAt.After(onT.CollectedAt) {
				onT = q
			}
			continue
		}
		if before == nil || d.After(domain.CivilDate(before.CollectionDate)) ||
			(d.Equal(domain.CivilDate(before.CollectionDate)) && q.CollectedAt.After(before.CollectedAt)) {
			before = q
		}
	}
	if onT != nil {
		return *onT, true, false
	}
	if before != nil && domain.DaysBetween(before.CollectionDate, t) <= carryDays {
		return *before, true, true
	}
	return domain.Quote{}, false, false
}

func geoMean(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := 0.0
	for _, x := range xs {
		if x <= 0 {
			return math.NaN()
		}
		s += math.Log(x)
	}
	return math.Exp(s / float64(len(xs)))
}

func MonthlyAverage(dailies []Point, month time.Time) (Point, bool) {
	month = domain.CivilDate(month)
	y, m, _ := month.Date()
	var sum float64
	var n, nQ, nC int
	var covSum float64
	low := false
	for _, p := range dailies {
		py, pm, _ := p.Date.Date()
		if p.Code != domain.CodeDomestic || p.Frequency != domain.FreqDaily {
			continue
		}
		if py != y || pm != m {
			continue
		}
		sum += p.Value
		n++
		nQ += p.NQuotes
		nC += p.NCarried
		covSum += p.Coverage
		if p.Quality == domain.QualityLowCoverage {
			low = true
		}
	}
	if n == 0 {
		return Point{}, false
	}
	q := domain.QualityOK
	if low {
		q = domain.QualityLowCoverage
	}
	return Point{
		Code:      domain.CodeMonthly,
		Frequency: domain.FreqMonthly,
		Date:      time.Date(y, m, 1, 0, 0, 0, 0, domain.IST),
		Value:     sum / float64(n),
		NQuotes:   nQ,
		NCarried:  nC,
		Coverage:  covSum / float64(n),
		Quality:   q,
	}, true
}
