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
	all := normaliser.Round2(raw * factor * Seasonal(origin, dest, day))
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

// Seasonal is 1.0 on the June base, then monsoon easing, festive lift, and
// calendar spikes so the national Laspeyres series is not a flat line at 100.
func Seasonal(origin, dest string, day time.Time) float64 {
	d := domain.CivilDate(day)
	start, _ := domain.ParseDate("2026-06-01")
	n := domain.DaysBetween(start, d)
	phase := float64((int(origin[0]) + int(dest[0])) % 11)
	wave := 1 + 0.07*math.Sin(2*math.Pi*(float64(n)+phase)/28)
	return wave * monthEnvelope(origin, dest, d) * eventSpike(origin, dest, d)
}

func monthEnvelope(origin, dest string, day time.Time) float64 {
	m := day.Month()
	var table map[time.Month]float64
	switch dest {
	case "LHR":
		table = map[time.Month]float64{
			time.June: 1.00, time.July: 1.14, time.August: 1.18,
			time.September: 1.04, time.October: 0.96, time.November: 0.92,
		}
	case "DXB", "SIN", "BKK":
		table = map[time.Month]float64{
			time.June: 1.00, time.July: 1.08, time.August: 1.05,
			time.September: 0.97, time.October: 1.06, time.November: 1.22,
		}
	default:
		table = map[time.Month]float64{
			time.June: 1.00, time.July: 0.90, time.August: 0.93,
			time.September: 1.08, time.October: 1.16, time.November: 1.22,
		}
		if origin == "DEL" && dest == "BOM" {
			for k, v := range table {
				table[k] = 1 + (v-1)*0.75
			}
		}
	}
	if v, ok := table[m]; ok {
		return v
	}
	return 1
}

func eventSpike(origin, dest string, day time.Time) float64 {
	intl := dest == "DXB" || dest == "SIN" || dest == "BKK" || dest == "LHR"
	south := dest == "MAA" || dest == "HYD" || dest == "BLR" || origin == "BLR" || origin == "MAA" || origin == "HYD"
	switch {
	case inRange(day, "2026-08-13", "2026-08-17"):
		if intl {
			return 1.05
		}
		return 1.12
	case inRange(day, "2026-09-12", "2026-09-16"):
		if south {
			return 1.16
		}
		if intl {
			return 1.03
		}
		return 1.07
	case inRange(day, "2026-10-17", "2026-10-22"):
		if intl {
			return 1.08
		}
		return 1.16
	case inDiwali(day):
		if intl {
			return 1.38
		}
		if origin == "DEL" && dest == "BOM" {
			return 1.42
		}
		if dest == "CCU" || dest == "BOM" {
			return 1.62
		}
		return 1.55
	}
	return 1
}

func inRange(day time.Time, fromS, toS string) bool {
	d := domain.CivilDate(day)
	from, _ := domain.ParseDate(fromS)
	to, _ := domain.ParseDate(toS)
	return !d.Before(from) && !d.After(to)
}

func inDiwali(day time.Time) bool {
	return inRange(day, "2026-11-05", "2026-11-12")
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
