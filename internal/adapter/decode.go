package adapter

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// Known reports whether source is one of the six SIH adapters (or an alias).
func Known(source string) bool {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "indigo", "6e", "airindia", "air_india", "ai",
		"akasa", "qp", "easemytrip", "emt", "makemytrip", "mmt", "cleartrip", "ct":
		return true
	default:
		return false
	}
}

// extractJSON returns the first JSON value in b. Playwright and Python
// sometimes print a status code or log line before the CollectResult object.
func extractJSON(b []byte) []byte {
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return b
	}
	i := bytes.IndexByte(b, '{')
	if i < 0 {
		i = bytes.IndexByte(b, '[')
	}
	if i < 0 {
		return b
	}
	dec := json.NewDecoder(bytes.NewReader(b[i:]))
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		return b[i:]
	}
	return raw
}

func (q *Quote) UnmarshalJSON(data []byte) error {
	var aux struct {
		AirlineIATA   string          `json:"airline_iata"`
		FlightKey     json.RawMessage `json:"flight_key"`
		IsDirect      json.RawMessage `json:"is_direct"`
		Currency      string          `json:"currency"`
		BaseFare      float64         `json:"base_fare"`
		Taxes         float64         `json:"taxes"`
		FuelSurcharge float64         `json:"fuel_surcharge"`
		AirportFees   float64         `json:"airport_fees"`
		ConvFee       float64         `json:"conv_fee"`
		AllInCPI      float64         `json:"all_in_cpi"`
		AllInConsumer float64         `json:"all_in_consumer"`
		FareBrand     json.RawMessage `json:"fare_brand"`
		Refundable    json.RawMessage `json:"refundable"`
		Warnings      []string        `json:"warnings"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	cur := strings.TrimSpace(aux.Currency)
	if cur == "" {
		cur = "INR"
	}
	*q = Quote{
		AirlineIATA:   strings.ToUpper(strings.TrimSpace(aux.AirlineIATA)),
		FlightKey:     jsonStringPtr(aux.FlightKey),
		IsDirect:      jsonBool(aux.IsDirect, true),
		Currency:      cur,
		BaseFare:      aux.BaseFare,
		Taxes:         aux.Taxes,
		FuelSurcharge: aux.FuelSurcharge,
		AirportFees:   aux.AirportFees,
		ConvFee:       aux.ConvFee,
		AllInCPI:      aux.AllInCPI,
		AllInConsumer: aux.AllInConsumer,
		FareBrand:     jsonStringPtr(aux.FareBrand),
		Refundable:    jsonBoolPtr(aux.Refundable),
		Warnings:      aux.Warnings,
	}
	return nil
}

func jsonStringPtr(raw json.RawMessage) *string {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		return &s
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		s := n.String()
		return &s
	}
	return nil
}

func jsonBool(raw json.RawMessage, def bool) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return def
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return b
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err == nil {
		return n != 0
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		v, err := strconv.ParseBool(s)
		if err == nil {
			return v
		}
	}
	return def
}

func jsonBoolPtr(raw json.RawMessage) *bool {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	v := jsonBool(raw, false)
	return &v
}

type capBuffer struct {
	max int
	buf bytes.Buffer
}

func (c *capBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if c.buf.Len() >= c.max {
		return n, nil
	}
	remain := c.max - c.buf.Len()
	if len(p) > remain {
		p = p[:remain]
	}
	_, err := c.buf.Write(p)
	return n, err
}

func (c *capBuffer) Bytes() []byte  { return c.buf.Bytes() }
func (c *capBuffer) String() string { return c.buf.String() }
func (c *capBuffer) Len() int       { return c.buf.Len() }
