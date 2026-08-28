package fixture

import (
	"testing"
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
