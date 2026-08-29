package adapter

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExtractJSONSkipsLeadingNoise(t *testing.T) {
	raw := extractJSON([]byte("123\n{\"source\":\"indigo\",\"mode\":\"fixture\",\"quotes\":[],\"http_status\":200,\"error\":null,\"warnings\":[]}\n"))
	var res Result
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	if res.Source != "indigo" || res.Mode != "fixture" {
		t.Fatalf("got %+v", res)
	}
}

func TestQuoteNumericFlightKey(t *testing.T) {
	var q Quote
	err := json.Unmarshal([]byte(`{
		"airline_iata":"6E","flight_key":201,"is_direct":1,"currency":"INR",
		"base_fare":4000,"taxes":480,"fuel_surcharge":200,"airport_fees":120,
		"conv_fee":299,"all_in_cpi":4800,"all_in_consumer":5099
	}`), &q)
	if err != nil {
		t.Fatal(err)
	}
	if q.FlightKey == nil || *q.FlightKey != "201" {
		t.Fatalf("flight_key=%v", q.FlightKey)
	}
	if !q.IsDirect {
		t.Fatal("is_direct")
	}
	if q.AllInCPI != 4800 {
		t.Fatalf("cpi=%v", q.AllInCPI)
	}
}

func TestKnownSources(t *testing.T) {
	if !Known("easemytrip") || !Known("6E") || Known("booking.com") || Known("") {
		t.Fatal("allowlist")
	}
}

func TestCapBuffer(t *testing.T) {
	c := &capBuffer{max: 8}
	n, err := c.Write([]byte("abcdefghijklmnop"))
	if err != nil || n != 16 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if c.String() != "abcdefgh" {
		t.Fatalf("buf=%q", c.String())
	}
}

func TestCollectUnknownSource(t *testing.T) {
	_, err := CollectTimeout("not-a-source", `{"origin":"DEL","dest":"BOM"}`, "2026-11-24", "fixture", false)
	if err == nil || !strings.Contains(err.Error(), "unknown source") {
		t.Fatalf("err=%v", err)
	}
}
