package fixture

import (
	"math"
	"time"

	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/normaliser"
)

var baseCPI = map[string]float64{
	"DELBOM": 5500, "DELBLR": 5000, "BOMBLR": 4500, "DELHYD": 4200,
	"DELCCU": 5500, "DELMAA": 5200, "BOMMAA": 4000, "BLRHYD": 3800,
	"DELDXB": 12500, "BOMDXB": 11800, "DELSIN": 15500, "BOMLHR": 35500,
	"DELBKK": 14200,
}

func Price(origin, dest, sourceCode string, day time.Time) (base, taxes, fuel, airport, conv, cpi, consumer float64) {
	key := origin + dest
	raw := baseCPI[key]
	if raw == 0 {
		raw = 8000
	}
	factor := 1.0
	switch sourceCode {
	case "airindia":
		factor = 1.08
	case "akasa":
		factor = 0.95
	case "easemytrip":
		conv = 299
	case "makemytrip":
		conv = 349
	case "cleartrip":
		conv = 249
	}
	start, _ := domain.ParseDate("2026-06-01")
	n := domain.DaysBetween(start, day)
	wave := 1 + 0.03*math.Sin(2*math.Pi*float64(n)/28)
	spike := 1.0
	if inDiwali(day) {
		spike = 1.55
	}
	all := normaliser.Round2(raw * factor * wave * spike)
	taxes = normaliser.Round2(all * 0.12)
	fuel = normaliser.Round2(all * 0.05)
	airport = 120
	base = normaliser.Round2(all - taxes - fuel - airport)
	if base < 1 {
		base = all
		taxes, fuel, airport = 0, 0, 0
	}
	cpi = normaliser.Round2(base + taxes + fuel + airport)
	consumer = normaliser.Round2(cpi + conv)
	return
}

func inDiwali(day time.Time) bool {
	d := domain.CivilDate(day)
	from, _ := domain.ParseDate("2026-11-05")
	to, _ := domain.ParseDate("2026-11-12")
	return !d.Before(from) && !d.After(to)
}

func SeedRange() (from, to time.Time) {
	from, _ = domain.ParseDate("2026-06-01")
	to, _ = domain.ParseDate("2026-11-15")
	return
}

func AirlineIATA(sourceCode string) string {
	switch sourceCode {
	case "airindia":
		return "AI"
	case "akasa":
		return "QP"
	default:
		return "6E"
	}
}
