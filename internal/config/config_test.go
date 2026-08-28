package config

import (
	"strings"
	"testing"
)

func TestNeonSSL(t *testing.T) {
	got := neonSSL("postgres://u:p@ep-x.ap-southeast-1.aws.neon.tech/neondb")
	if got != "postgres://u:p@ep-x.ap-southeast-1.aws.neon.tech/neondb?sslmode=require" {
		t.Fatalf("got %s", got)
	}
	already := "postgres://u:p@ep-x.aws.neon.tech/db?sslmode=require"
	if neonSSL(already) != already {
		t.Fatal("should not double sslmode")
	}
}

func TestNeonURLStripsPooler(t *testing.T) {
	in := "postgresql://u:p@ep-x-pooler.c-5.us-east-2.aws.neon.tech/neondb?sslmode=require"
	got := neonURL(in)
	if strings.Contains(got, "-pooler.") {
		t.Fatalf("expected direct host, got %s", got)
	}
	if !strings.Contains(got, "ep-x.c-5.us-east-2.aws.neon.tech") {
		t.Fatalf("got %s", got)
	}
}
