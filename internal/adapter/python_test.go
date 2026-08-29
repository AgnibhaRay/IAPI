package adapter

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestCollectSixSourcesFixture(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 required")
	}
	cell := `{"origin":"DEL","dest":"BOM","cabin":"ECONOMY","trip_type":"ONE_WAY"}`
	airline := map[string]string{"indigo": "6E", "airindia": "AI", "akasa": "QP"}
	for src, iata := range airline {
		res, err := CollectTimeout(src, cell, "2026-11-24", "fixture", false)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if res.Error != nil {
			t.Fatalf("%s error %s", src, *res.Error)
		}
		if len(res.Quotes) != 1 {
			t.Fatalf("%s quotes=%d want 1", src, len(res.Quotes))
		}
		if res.Quotes[0].AirlineIATA != iata {
			t.Fatalf("%s iata=%s want %s", src, res.Quotes[0].AirlineIATA, iata)
		}
		if res.Quotes[0].ConvFee != 0 {
			t.Fatalf("%s conv_fee=%v want 0", src, res.Quotes[0].ConvFee)
		}
		if res.Quotes[0].AllInCPI <= 0 {
			t.Fatalf("%s empty CPI", src)
		}
	}
	for _, src := range []string{"easemytrip", "makemytrip", "cleartrip"} {
		res, err := CollectTimeout(src, cell, "2026-11-24", "fixture", false)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if res.Error != nil {
			t.Fatalf("%s error %s", src, *res.Error)
		}
		if len(res.Quotes) < 2 || len(res.Quotes) > 3 {
			t.Fatalf("%s quotes=%d want 2 or 3", src, len(res.Quotes))
		}
		for _, q := range res.Quotes {
			if q.ConvFee <= 0 {
				t.Fatalf("%s expected convenience fee, got %v", src, q.ConvFee)
			}
			want := round2(q.AllInCPI + q.ConvFee)
			if q.AllInConsumer != want {
				t.Fatalf("%s consumer=%v want %v", src, q.AllInConsumer, want)
			}
		}
	}
}

func TestCollectJSONContract(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 required")
	}
	res, err := CollectTimeout("indigo", `{"origin":"DEL","dest":"BOM"}`, "2026-11-24", "fixture", false)
	if err != nil {
		t.Fatal(err)
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(res.Raw, &probe); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"source", "mode", "quotes", "http_status", "error", "warnings"} {
		if _, ok := probe[k]; !ok {
			t.Fatalf("missing key %s", k)
		}
	}
}

func TestCollectLiveFallsBackWithoutBrowser(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 required")
	}
	t.Setenv("IAPI_LIVE_BROWSER", "0")
	cell := `{"origin":"DEL","dest":"BOM","cabin":"ECONOMY","trip_type":"ONE_WAY","require_direct":true}`
	res, err := CollectTimeout("easemytrip", cell, "2026-09-22", "live", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Quotes) < 1 {
		t.Fatalf("quotes=%d", len(res.Quotes))
	}
	if res.Mode != "fixture" {
		t.Fatalf("mode=%s", res.Mode)
	}
	joined := strings.Join(res.Warnings, ",")
	if !strings.Contains(joined, "LIVE_SKIPPED:LOW_MEMORY") {
		t.Fatalf("warnings=%v", res.Warnings)
	}
	if res.Quotes[0].FlightKey != nil {
		_ = *res.Quotes[0].FlightKey
	}
}

func round2(x float64) float64 {
	return float64(int(x*100+0.5)) / 100
}
