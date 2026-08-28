package domain

import "time"

// DepartureDate applies the BLS weekday lock: collection date + lead days,
// then roll forward 0–6 days so the departure weekday matches cell DOW
// (Monday=0 … Sunday=6).
func DepartureDate(collection time.Time, leadDays, dow int) time.Time {
	d := CivilDate(collection).AddDate(0, 0, leadDays)
	want := lldDOWToGo(dow)
	for d.Weekday() != want {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

func lldDOWToGo(dow int) time.Weekday {
	// LLD Monday=0 … Sunday=6  →  Go Sunday=0, Monday=1, …
	return time.Weekday((dow + 1) % 7)
}
