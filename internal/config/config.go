package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/AgnibhaRay/IAPI/internal/domain"
)

type Config struct {
	DatabaseURL      string
	ListenAddr       string
	SamplePath       string
	SampleTag        string
	WeightYear       int
	BaseDate         time.Time
	CarryForwardDays int
	MigrationsDir    string
}

func Load() Config {
	loadDotEnv()
	base, err := domain.ParseDate(env("IAPI_BASE_DATE", "2026-06-01"))
	if err != nil {
		base, _ = domain.ParseDate("2026-06-01")
	}
	return Config{
		DatabaseURL:      neonURL(env("DATABASE_URL", "postgres://iapi:iapi@127.0.0.1:5434/iapi?sslmode=disable")),
		ListenAddr:       listenAddr(),
		SamplePath:       env("IAPI_SAMPLE_PATH", "data/sample/sample_v1.yaml"),
		SampleTag:        env("IAPI_SAMPLE_TAG", "v1.0"),
		WeightYear:       envInt("IAPI_WEIGHT_YEAR", 2025),
		BaseDate:         base,
		CarryForwardDays: envInt("CARRY_FORWARD_DAYS", 7),
		MigrationsDir:    env("IAPI_MIGRATIONS", "migrations"),
	}
}

func listenAddr() string {
	if v := os.Getenv("IAPI_LISTEN"); v != "" {
		return v
	}
	if p := os.Getenv("PORT"); p != "" {
		if strings.HasPrefix(p, ":") {
			return p
		}
		return ":" + p
	}
	return ":8088"
}

// neonURL makes Neon URLs usable from a long-running Go process.
// Console copies often include the PgBouncer `-pooler` host, which breaks
// goose advisory locks and pgx pools. Direct host is used unless IAPI_USE_POOLER=1.
func neonURL(url string) string {
	url = neonSSL(url)
	if strings.Contains(url, "neon.tech") && os.Getenv("IAPI_USE_POOLER") != "1" {
		url = strings.Replace(url, "-pooler.", ".", 1)
	}
	return url
}

func neonSSL(url string) string {
	if !strings.Contains(url, "neon.tech") || strings.Contains(url, "sslmode=") {
		return url
	}
	if strings.Contains(url, "?") {
		return url + "&sslmode=require"
	}
	return url + "?sslmode=require"
}

func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for range 6 {
		p := filepath.Join(dir, ".env")
		if _, err := os.Stat(p); err == nil {
			_ = applyDotEnv(p)
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func applyDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key == "" {
			continue
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
	return sc.Err()
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return def
}
