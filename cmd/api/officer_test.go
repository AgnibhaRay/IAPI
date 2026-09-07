package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AgnibhaRay/IAPI/internal/config"
)

func TestRequireOfficerUnsetAllows(t *testing.T) {
	t.Setenv("IAPI_OFFICER_KEY", "")
	h := requireOfficer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestRequireOfficerRejectsWithoutKey(t *testing.T) {
	t.Setenv("IAPI_OFFICER_KEY", "secret")
	h := requireOfficer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/admin/compile", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRequireOfficerAcceptsHeaderAndBearer(t *testing.T) {
	t.Setenv("IAPI_OFFICER_KEY", "secret")
	h := requireOfficer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Officer-Key", "secret")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("header status=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer secret")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("bearer status=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Officer-Key", "wrong")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong key status=%d", rec.Code)
	}
}

func TestHandleCollectLiveHonoursOfficerKey(t *testing.T) {
	t.Setenv("IAPI_OFFICER_KEY", "secret")
	resetLiveGates()
	h := requireOfficer(handleCollectLive(nil, config.Config{}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/collect/live?source=indigo&origin=DEL&dest=BOM&mode=fixture", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}
