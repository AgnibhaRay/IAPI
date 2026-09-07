package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AgnibhaRay/IAPI/internal/config"
)

func resetLiveGates() {
	liveBusy.Store(false)
	liveLast = time.Time{}
}

func TestIsIATA(t *testing.T) {
	if !isIATA("DEL") || !isIATA("BOM") {
		t.Fatal("valid")
	}
	if isIATA("DE") || isIATA("del") || isIATA("D3L") || isIATA("DELL") || isIATA("") {
		t.Fatal("invalid")
	}
}

func TestHandleCollectLiveFixture(t *testing.T) {
	resetLiveGates()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	adapters := filepath.Join(root, "..", "..", "adapters")
	if _, err := os.Stat(filepath.Join(adapters, "collect.py")); err != nil {
		adapters = filepath.Join(root, "adapters")
	}
	t.Setenv("IAPI_ADAPTERS", adapters)
	t.Setenv("IAPI_LIVE_ASYNC", "0")
	t.Setenv("IAPI_LIVE_BROWSER", "0")

	req := httptest.NewRequest(http.MethodGet, "/v1/collect/live?source=easemytrip&origin=DEL&dest=BOM&mode=fixture&departure=2026-09-22", nil)
	rec := httptest.NewRecorder()
	handleCollectLive(nil, config.Config{})(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	quotes, _ := body["quotes"].([]any)
	if len(quotes) < 1 {
		t.Fatalf("quotes=%v", body["quotes"])
	}
}

func TestHandleCollectLiveRejectsUnknownSource(t *testing.T) {
	resetLiveGates()
	req := httptest.NewRequest(http.MethodGet, "/v1/collect/live?source=evil&origin=DEL&dest=BOM&mode=fixture", nil)
	rec := httptest.NewRecorder()
	handleCollectLive(nil, config.Config{})(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestHandleCollectLiveRejectsBadCell(t *testing.T) {
	resetLiveGates()
	req := httptest.NewRequest(http.MethodGet, "/v1/collect/live?source=indigo&origin=DE&dest=BOM&mode=fixture", nil)
	rec := httptest.NewRecorder()
	handleCollectLive(nil, config.Config{})(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestPublicCollectErr(t *testing.T) {
	if publicCollectErr(errStr("adapter json: cannot unmarshal number")) != "collector returned invalid JSON" {
		t.Fatal()
	}
	if publicCollectErr(errStr("adapter easemytrip: signal: killed")) != "collector stopped (host out of memory)" {
		t.Fatal()
	}
}

type errStr string

func (e errStr) Error() string { return string(e) }

func TestHandleCollectLiveLowMemFallback(t *testing.T) {
	resetLiveGates()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	adapters := filepath.Join(root, "..", "..", "adapters")
	if _, err := os.Stat(filepath.Join(adapters, "collect.py")); err != nil {
		t.Skip("adapters path")
	}
	t.Setenv("IAPI_ADAPTERS", adapters)
	t.Setenv("IAPI_LIVE_ASYNC", "0")
	t.Setenv("IAPI_LIVE_BROWSER", "0")

	req := httptest.NewRequest(http.MethodGet, "/v1/collect/live?source=easemytrip&origin=DEL&dest=BOM&mode=live&departure=2026-09-22", nil)
	rec := httptest.NewRecorder()
	handleCollectLive(nil, config.Config{})(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	quotes, _ := body["quotes"].([]any)
	if len(quotes) < 1 {
		t.Fatalf("expected fixture quotes, got %v", body)
	}
	if body["mode"] != "fixture" {
		t.Fatalf("mode=%v", body["mode"])
	}
	warns, _ := body["warnings"].([]any)
	joined := ""
	for _, w := range warns {
		joined += w.(string)
	}
	if !strings.Contains(joined, "LIVE_SKIPPED") {
		t.Fatalf("warnings=%v", warns)
	}
}
