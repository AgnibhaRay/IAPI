package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/AgnibhaRay/IAPI/internal/adapter"
	"github.com/AgnibhaRay/IAPI/internal/config"
	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/store"
	"github.com/google/uuid"
)

func main() {
	log.SetFlags(0)
	cfg := config.Load()
	ctx := context.Background()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer st.Close()

	go pingDB(context.Background(), st)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		db := "ok"
		code := http.StatusOK
		if err := st.Ping(ctx); err != nil {
			log.Print("health db: ", err)
			db = "down"
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, map[string]any{"status": "ok", "db": db, "collectors": collectorsReady()})
	})
	mux.HandleFunc("GET /v1/methodology", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"name":                    "India Airfare Price Index (IAPI)",
			"elementary":              "Jevons",
			"aggregate":               "Laspeyres",
			"base_date":               domain.FormatDate(cfg.BaseDate),
			"weight_year":             cfg.WeightYear,
			"domestic_lead_days":      21,
			"international_lead_days": 60,
			"cpi_price":               "all_in_cpi = base + taxes + fuel + airport; excludes OTA convenience fee",
			"carry_forward_days":      cfg.CarryForwardDays,
			"sample_tag":              cfg.SampleTag,
			"collectors":              "Python Playwright adapters emit CanonicalQuote JSON; the Go index engine never parses HTML",
		})
	})
	mux.HandleFunc("GET /v1/sample/current", func(w http.ResponseWriter, r *http.Request) {
		info, err := st.CurrentSample(r.Context(), cfg.SampleTag)
		if err != nil {
			httpError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, info)
	})
	mux.HandleFunc("GET /v1/indices", func(w http.ResponseWriter, r *http.Request) {
		code := q(r, "code", domain.CodeDomestic)
		freq := q(r, "frequency", domain.FreqDaily)
		from := q(r, "from", "2026-06-01")
		to := q(r, "to", domain.FormatDate(time.Now().In(domain.IST)))
		pts, err := st.LatestPoints(r.Context(), code, freq, from, to)
		if err != nil {
			httpError(w, err)
			return
		}
		if pts == nil {
			pts = []store.IndexPoint{}
		}
		writeJSON(w, http.StatusOK, store.IndexSeries{
			Code: code, Frequency: freq, BaseDate: domain.FormatDate(cfg.BaseDate), Points: pts,
		})
	})
	mux.HandleFunc("GET /v1/indices/{code}/contributions", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		date := q(r, "date", "")
		if date == "" {
			http.Error(w, `{"error":{"code":"MISSING_DATE"}}`, http.StatusBadRequest)
			return
		}
		rows, err := st.Contributions(r.Context(), code, date)
		if err != nil {
			httpError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"code": code, "date": date, "contributions": rows})
	})
	mux.HandleFunc("GET /v1/indices/{code}/quotes", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		date := q(r, "date", "")
		if date == "" {
			http.Error(w, `{"error":{"code":"MISSING_DATE"}}`, http.StatusBadRequest)
			return
		}
		rows, err := st.Lineage(r.Context(), code, date)
		if err != nil {
			httpError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"code": code, "date": date, "quotes": rows})
	})
	mux.HandleFunc("GET /v1/quotes", func(w http.ResponseWriter, r *http.Request) {
		rows, err := st.Quotes(r.Context(), q(r, "origin", ""), q(r, "dest", ""), q(r, "date", ""), q(r, "status", "ACCEPTED"))
		if err != nil {
			httpError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"quotes": rows})
	})
	mux.HandleFunc("GET /v1/exports/cpi-airfare.csv", func(w http.ResponseWriter, r *http.Request) {
		month := q(r, "month", "2026-08")
		pts, _, err := st.CSVMonth(r.Context(), month)
		if err != nil {
			httpError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", `attachment; filename="cpi-airfare-`+month+`.csv"`)
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"item_code", "item_name", "sector", "period", "index", "inflation_mom", "inflation_yoy", "coverage_pct", "quality_flag", "sample_version"})
		if len(pts) == 0 {
			cw.Flush()
			return
		}
		// Prefer monthly point if present, else last daily in month
		p := pts[len(pts)-1]
		item := "07321"
		name := "Airfare domestic"
		mom, yoy := "", ""
		if p.MomPct != nil {
			mom = strconv.FormatFloat(*p.MomPct, 'f', 2, 64)
		}
		if p.YoyPct != nil {
			yoy = strconv.FormatFloat(*p.YoyPct, 'f', 2, 64)
		}
		_ = cw.Write([]string{item, name, "U", month, fmt.Sprintf("%.4f", p.Value), mom, yoy,
			fmt.Sprintf("%.1f", p.Coverage), p.Quality, cfg.SampleTag})
		cw.Flush()
	})
	mux.HandleFunc("GET /v1/collect/live", requireOfficer(handleCollectLive(st, cfg)))
	mux.HandleFunc("POST /v1/collect/live", requireOfficer(handleCollectLive(st, cfg)))
	mux.HandleFunc("POST /v1/quotes/{id}/review", requireOfficer(handleQuoteReview(st)))
	mux.HandleFunc("POST /v1/admin/compile", requireOfficer(handleAdminCompile(st, cfg)))

	h := cors(mux)
	log.Printf("IAPI API on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, h); err != nil {
		log.Fatal(err)
	}
}

func q(r *http.Request, k, def string) string {
	if v := r.URL.Query().Get(k); v != "" {
		return v
	}
	return def
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, err error) {
	log.Print(err)
	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"error": map[string]string{"code": "INTERNAL", "message": err.Error()},
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Officer-Key, X-Officer-Actor")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func pingDB(ctx context.Context, st *store.Store) {
	d := keepaliveEvery()
	if d <= 0 {
		return
	}
	t := time.NewTicker(d)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c, cancel := context.WithTimeout(ctx, 8*time.Second)
			if err := st.Ping(c); err != nil {
				log.Print("keepalive db: ", err)
			}
			cancel()
		}
	}
}

func keepaliveEvery() time.Duration {
	if os.Getenv("IAPI_KEEPALIVE") == "0" {
		return 0
	}
	return 4 * time.Minute
}

var (
	liveMu   sync.Mutex
	liveLast time.Time
	liveJobs sync.Map
	liveBusy atomic.Bool
)

func collectorsReady() string {
	if adapter.Ready() {
		return "python"
	}
	return "missing"
}

func handleCollectLive(st *store.Store, cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	if id := q(r, "job", ""); id != "" {
		if len(id) > 64 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "BAD_JOB"}})
			return
		}
		v, ok := liveJobs.Load(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": map[string]string{"code": "JOB_NOT_FOUND"}, "status": "EXPIRED"})
			return
		}
		job := v.(liveJob)
		if job.Status == "RUNNING" {
			writeJSON(w, http.StatusAccepted, map[string]any{"status": "RUNNING", "job_id": id})
			return
		}
		writeJSON(w, job.Code, job.Body)
		return
	}

	source := strings.ToLower(q(r, "source", "easemytrip"))
	origin := strings.ToUpper(q(r, "origin", "DEL"))
	dest := strings.ToUpper(q(r, "dest", "BOM"))
	mode := q(r, "mode", "live")
	if mode != "live" && mode != "fixture" {
		mode = "live"
	}
	if !adapter.Known(source) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "UNKNOWN_SOURCE"}})
		return
	}
	fallback := true
	if v := r.URL.Query().Get("fallback"); v == "0" || v == "false" {
		fallback = false
	}
	if mode != "live" {
		fallback = false
	}
	departure := q(r, "departure", "")
	if departure == "" {
		now := time.Now().In(domain.IST)
		departure = domain.FormatDate(domain.DepartureDate(now, 21, 1))
	}
	if !isIATA(origin) || !isIATA(dest) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "BAD_CELL"}})
		return
	}
	if len(departure) != 10 || departure[4] != '-' || departure[7] != '-' {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "BAD_DEPARTURE"}})
		return
	}

	if mode == "live" {
		liveMu.Lock()
		wait := 8*time.Second - time.Since(liveLast)
		limited := !liveLast.IsZero() && wait > 0
		liveMu.Unlock()
		if limited {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error": map[string]string{"code": "RATE_LIMIT", "message": "live collect is rate-limited"},
			})
			return
		}
	}
	if !liveBusy.CompareAndSwap(false, true) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error": map[string]string{"code": "LIVE_BUSY", "message": "a collect is already running"},
		})
		return
	}
	if mode == "live" {
		liveMu.Lock()
		liveLast = time.Now()
		liveMu.Unlock()
	}

	if mode == "live" && os.Getenv("IAPI_LIVE_ASYNC") == "1" {
		id := uuid.NewString()
		liveJobs.Store(id, liveJob{Status: "RUNNING", Code: http.StatusAccepted})
		go func() {
			defer liveBusy.Store(false)
			runLiveJob(st, cfg, id, source, origin, dest, departure, fallback)
		}()
		writeJSON(w, http.StatusAccepted, map[string]any{
			"status": "RUNNING", "job_id": id, "mode": "live",
			"cell": map[string]string{"origin": origin, "dest": dest, "source": source, "departure": departure},
		})
		return
	}

	defer liveBusy.Store(false)
	code, body := collectLiveResult(st, cfg, source, origin, dest, departure, mode, fallback)
	writeJSON(w, code, body)
	}
}

type liveJob struct {
	Status string
	Code   int
	Body   map[string]any
}

func runLiveJob(st *store.Store, cfg config.Config, id, source, origin, dest, departure string, fallback bool) {
	code, body := collectLiveResult(st, cfg, source, origin, dest, departure, "live", fallback)
	body["status"] = "DONE"
	body["job_id"] = id
	liveJobs.Store(id, liveJob{Status: "DONE", Code: code, Body: body})
	time.AfterFunc(3*time.Minute, func() { liveJobs.Delete(id) })
}

func collectLiveResult(st *store.Store, cfg config.Config, source, origin, dest, departure, mode string, fallback bool) (int, map[string]any) {
	cell, _ := json.Marshal(map[string]any{
		"origin": origin, "dest": dest, "cabin": "ECONOMY", "trip_type": "ONE_WAY",
		"require_direct": true, "source_code": source,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	res, err := adapter.Collect(ctx, source, string(cell), departure, mode, fallback)
	meta := map[string]any{
		"cell":      map[string]any{"origin": origin, "dest": dest, "source": source, "cabin": "ECONOMY", "require_direct": true},
		"departure": departure,
		"note":      "CPI price = base + taxes + fuel + airport. OTA convenience fee is stored separately.",
	}
	if err != nil {
		meta["error"] = map[string]string{"code": "COLLECTOR_UNAVAILABLE", "message": publicCollectErr(err)}
		meta["quotes"] = []any{}
		meta["hint"] = "Replay fixture if the live source is blocked or the host is out of RAM."
		return http.StatusServiceUnavailable, meta
	}
	quotes := res.Quotes
	if quotes == nil {
		quotes = []adapter.Quote{}
	}
	meta["source"] = res.Source
	meta["mode"] = res.Mode
	meta["quotes"] = quotes
	meta["http_status"] = res.HTTPStatus
	meta["error"] = res.Error
	meta["warnings"] = res.Warnings
	if st != nil && res.Mode == "live" && len(quotes) > 0 && res.Error == nil {
		col := domain.CivilDate(time.Now().In(domain.IST))
		dep, err := domain.ParseDate(departure)
		if err == nil {
			sid, err := st.SampleIDByTag(context.Background(), cfg.SampleTag)
			if err == nil {
				ing, err := st.IngestLiveQuotes(context.Background(), sid, origin, dest, source, col, dep, quotes)
				if err != nil {
					log.Printf("ingest live %s: %v", source, err)
				} else {
					meta["ingested"] = ing.Inserted
					if ing.ScaleRatio > 0 {
						meta["scale_ratio"] = ing.ScaleRatio
					}
				}
			}
		}
	}
	return http.StatusOK, meta
}

func isIATA(s string) bool {
	if len(s) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		c := s[i]
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

func publicCollectErr(err error) string {
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "unknown source"):
		return "unknown source"
	case strings.Contains(s, "adapter json"):
		return "collector returned invalid JSON"
	case strings.Contains(s, "killed"), strings.Contains(s, "signal"):
		return "collector stopped (host out of memory)"
	default:
		return "collector unavailable"
	}
}
