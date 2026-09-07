package fixture

import (
	"testing"

	"github.com/AgnibhaRay/IAPI/internal/domain"
)

func TestAirlineIATAAndOTAFee(t *testing.T) {
	if got := AirlineIATA("airindia"); got != "AI" {
		t.Fatalf("airindia iata=%s", got)
	}
	if got := AirlineIATA("akasa"); got != "QP" {
		t.Fatalf("akasa iata=%s", got)
	}
	if got := AirlineIATA("indigo"); got != "6E" {
		t.Fatalf("indigo iata=%s", got)
	}
	from, _ := SeedRange()
	_, _, _, _, conv, _, _ := Price("DEL", "BOM", "makemytrip", from)
	if conv != 349 {
		t.Fatalf("mmt conv=%v", conv)
	}
	_, _, _, _, conv, cpi, consumer := Price("DEL", "BOM", "akasa", from)
	if conv != 0 {
		t.Fatalf("akasa conv=%v", conv)
	}
	if consumer != cpi {
		t.Fatalf("airline consumer=%v cpi=%v", consumer, cpi)
	}
	_, _, _, _, conv, _, _ = Price("DEL", "BOM", "cleartrip", from)
	if conv != 249 {
		t.Fatalf("cleartrip conv=%v", conv)
	}
}

func TestSeasonalMovesNationalShape(t *testing.T) {
	jun, _ := SeedRange()
	jul, _ := domain.ParseDate("2026-07-15")
	oct, _ := domain.ParseDate("2026-10-19")
	diwali, _ := domain.ParseDate("2026-11-08")
	_, _, _, _, _, junCPI, _ := Price("DEL", "BLR", "indigo", jun)
	_, _, _, _, _, julCPI, _ := Price("DEL", "BLR", "indigo", jul)
	_, _, _, _, _, octCPI, _ := Price("DEL", "BLR", "indigo", oct)
	_, _, _, _, _, diwaliCPI, _ := Price("DEL", "BLR", "indigo", diwali)
	if julCPI >= junCPI {
		t.Fatalf("monsoon should ease vs June: jul=%v jun=%v", julCPI, junCPI)
	}
	if octCPI <= junCPI*1.08 {
		t.Fatalf("Dussehra/October should lift vs June: oct=%v jun=%v", octCPI, junCPI)
	}
	if diwaliCPI <= octCPI {
		t.Fatalf("Diwali should exceed October: diwali=%v oct=%v", diwaliCPI, octCPI)
	}
	if Seasonal("BOM", "LHR", diwali) >= Seasonal("DEL", "CCU", diwali) {
		t.Fatalf("domestic Diwali should outpace LHR")
	}
}
