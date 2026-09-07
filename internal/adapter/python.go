package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// SourceAdapter is the LLD collect surface. Live sources are Python; Go only sees JSON.
type SourceAdapter interface {
	Collect(ctx context.Context, source, cellJSON, departure, mode string, fallback bool) (Result, error)
}

type PythonCLI struct{}

func (PythonCLI) Collect(ctx context.Context, source, cellJSON, departure, mode string, fallback bool) (Result, error) {
	return Collect(ctx, source, cellJSON, departure, mode, fallback)
}

type Result struct {
	Source     string          `json:"source"`
	Mode       string          `json:"mode"`
	Quotes     []Quote         `json:"quotes"`
	HTTPStatus *int            `json:"http_status"`
	Error      *string         `json:"error"`
	Warnings   []string        `json:"warnings"`
	Raw        json.RawMessage `json:"-"`
}

type Quote struct {
	AirlineIATA   string   `json:"airline_iata"`
	FlightKey     *string  `json:"flight_key"`
	IsDirect      bool     `json:"is_direct"`
	Currency      string   `json:"currency"`
	BaseFare      float64  `json:"base_fare"`
	Taxes         float64  `json:"taxes"`
	FuelSurcharge float64  `json:"fuel_surcharge"`
	AirportFees   float64  `json:"airport_fees"`
	ConvFee       float64  `json:"conv_fee"`
	AllInCPI      float64  `json:"all_in_cpi"`
	AllInConsumer float64  `json:"all_in_consumer"`
	FareBrand     *string  `json:"fare_brand"`
	Refundable    *bool    `json:"refundable"`
	Warnings      []string `json:"warnings"`
}

// Collect execs adapters/collect.py. Go never parses HTML.
func Collect(ctx context.Context, source, cellJSON, departure, mode string, fallback bool) (Result, error) {
	if !Known(source) {
		return Result{}, fmt.Errorf("unknown source")
	}
	py := os.Getenv("IAPI_PYTHON")
	if py == "" {
		py = "python3"
	}
	dir := os.Getenv("IAPI_ADAPTERS")
	if dir == "" {
		dir = findAdapters()
	}
	args := []string{"collect.py", "--source", source, "--cell", cellJSON, "--departure", departure, "--mode", mode}
	if fallback {
		args = append(args, "--fallback-fixture")
	}
	cmd := exec.CommandContext(ctx, py, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"PYTHONUNBUFFERED=1",
		"PYTHONDONTWRITEBYTECODE=1",
		"MALLOC_ARENA_MAX=2",
	)
	stdout := &capBuffer{max: 1 << 20}
	stderr := &capBuffer{max: 64 << 10}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	runErr := cmd.Run()
	out := extractJSON(stdout.Bytes())
	if len(bytes.TrimSpace(out)) == 0 {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && runErr != nil {
			msg = runErr.Error()
		}
		if msg == "" {
			msg = "empty stdout"
		}
		return Result{}, fmt.Errorf("adapter %s: %s", source, shortErr(msg))
	}
	var res Result
	if err := json.Unmarshal(out, &res); err != nil {
		return Result{}, fmt.Errorf("adapter json: %w", err)
	}
	res.Raw = append(json.RawMessage(nil), out...)
	return res, nil
}

func shortErr(msg string) string {
	msg = strings.ReplaceAll(msg, "\n", " ")
	if len(msg) > 240 {
		return msg[:240]
	}
	return msg
}

func findAdapters() string {
	wd, _ := os.Getwd()
	for i := 0; i < 6; i++ {
		p := filepath.Join(wd, "adapters")
		if _, err := os.Stat(filepath.Join(p, "collect.py")); err == nil {
			return p
		}
		wd = filepath.Dir(wd)
	}
	return "adapters"
}

func Ready() bool {
	_, err := os.Stat(filepath.Join(findAdapters(), "collect.py"))
	return err == nil
}

func CollectTimeout(source, cellJSON, departure, mode string, fallback bool) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return Collect(ctx, source, cellJSON, departure, mode, fallback)
}
