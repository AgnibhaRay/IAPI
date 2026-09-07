package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AgnibhaRay/IAPI/internal/config"
	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/store"
	"github.com/google/uuid"
)

func officerKey() string {
	return strings.TrimSpace(os.Getenv("IAPI_OFFICER_KEY"))
}

func officerOK(r *http.Request) bool {
	key := officerKey()
	if key == "" {
		return true
	}
	got := strings.TrimSpace(r.Header.Get("X-Officer-Key"))
	if got == "" {
		a := r.Header.Get("Authorization")
		if strings.HasPrefix(strings.ToLower(a), "bearer ") {
			got = strings.TrimSpace(a[7:])
		}
	}
	if len(got) != len(key) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(key)) == 1
}

func officerActor(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("X-Officer-Actor")); v != "" {
		return v
	}
	return "officer"
}

func requireOfficer(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !officerOK(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"error": map[string]string{"code": "UNAUTHORIZED", "message": "officer key required"},
			})
			return
		}
		next(w, r)
	}
}

func handleQuoteReview(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "BAD_ID"}})
			return
		}
		var body struct {
			Decision string `json:"decision"`
			Reason   string `json:"reason"`
			Note     string `json:"note"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Decision == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "BAD_REVIEW"}})
			return
		}
		reason := body.Reason
		if reason == "" {
			reason = body.Note
		}
		res, err := st.ReviewQuote(r.Context(), id, body.Decision, reason, officerActor(r))
		if err != nil {
			if strings.Contains(err.Error(), "decision") {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "BAD_REVIEW", "message": err.Error()}})
				return
			}
			writeJSON(w, http.StatusNotFound, map[string]any{"error": map[string]string{"code": "QUOTE_NOT_FOUND"}})
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

func handleAdminCompile(st *store.Store, cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dateStr := q(r, "date", "")
		if dateStr == "" {
			var body struct {
				Date string `json:"date"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			dateStr = body.Date
		}
		if dateStr == "" {
			dateStr = domain.FormatDate(time.Now().In(domain.IST))
		}
		day, err := domain.ParseDate(dateStr)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "BAD_DATE"}})
			return
		}
		sid, err := st.SampleIDByTag(r.Context(), cfg.SampleTag)
		if err != nil {
			httpError(w, err)
			return
		}
		if err := st.RecompileDate(r.Context(), sid, cfg.WeightYear, day, cfg.BaseDate, cfg.CarryForwardDays, officerActor(r), "officer recompile"); err != nil {
			httpError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "compiled", "date": domain.FormatDate(day), "sample": cfg.SampleTag,
		})
	}
}
