package domain

import (
	"testing"
	"time"
)

func TestDepartureDate_TuesdayLock(t *testing.T) {
	tuesday := 1 // LLD Monday=0
	// Several collection dates; +21 then roll must land on Tuesday.
	starts := []string{
		"2026-06-01", // Monday
		"2026-06-02",
		"2026-06-03",
		"2026-06-04",
		"2026-06-07", // Sunday
		"2026-08-28",
	}
	for _, s := range starts {
		col, err := ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		dep := DepartureDate(col, 21, tuesday)
		if dep.Weekday() != time.Tuesday {
			t.Errorf("collection %s: departure %s is %s, want Tuesday",
				s, FormatDate(dep), dep.Weekday())
		}
		min := CivilDate(col).AddDate(0, 0, 21)
		if dep.Before(min) {
			t.Errorf("departure %s is before collection+21 %s", FormatDate(dep), FormatDate(min))
		}
		if DaysBetween(min, dep) > 6 {
			t.Errorf("rolled more than 6 days from %s to %s", FormatDate(min), FormatDate(dep))
		}
	}
}
