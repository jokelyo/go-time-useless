package utime

import (
	"testing"
	"time"
	_ "time/tzdata" // America/New_York must resolve on any test machine.
)

func TestUnitSeconds(t *testing.T) {
	tests := []struct {
		name string
		unit time.Duration
		want time.Duration
	}{
		{"Scaramucci", Scaramucci, 950400 * time.Second},
		{"Mooch", Mooch, 950400 * time.Second},
		{"Zacharia", Zacharia, 432000 * time.Second},
		{"Zach", Zach, 432000 * time.Second},
		{"Shake", Shake, 10 * time.Nanosecond},
		{"Jiffy", Jiffy, 10 * time.Millisecond},
		{"Nanocentury", Nanocentury, 3155760000 * time.Nanosecond},
		{"Microcentury", Microcentury, 52*time.Minute + 35760*time.Millisecond},
		{"Fortnight", Fortnight, 1209600 * time.Second},
		{"Clarke", Clarke, 86400 * time.Second},
		{"Mingo", Mingo, 864000 * time.Second},
		{"Cowznofski", Cowznofski, 8640000 * time.Second},
		{"Friedman", Friedman, 15778476 * time.Second},
	}
	for _, tt := range tests {
		if tt.unit != tt.want {
			t.Errorf("%s = %v, want %v", tt.name, tt.unit, tt.want)
		}
	}
}

// TestPoliticalUnitsFromDates recomputes each political unit from its
// inclusive calendar dates in America/New_York, so the counting rule is
// checked in code and not only in comments.
func TestPoliticalUnitsFromDates(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		unit       time.Duration
		first, end time.Time // end is midnight after the last day in office
	}{
		{"Scaramucci", Scaramucci, time.Date(2017, 7, 21, 0, 0, 0, 0, ny), time.Date(2017, 8, 1, 0, 0, 0, 0, ny)},
		{"Zacharia", Zacharia, time.Date(2026, 10, 12, 0, 0, 0, 0, ny), time.Date(2026, 10, 17, 0, 0, 0, 0, ny)},
	}
	for _, tt := range tests {
		if got := tt.end.Sub(tt.first); got != tt.unit {
			t.Errorf("%s from dates = %v, constant = %v", tt.name, got, tt.unit)
		}
	}
}

func TestCenturyUnits(t *testing.T) {
	const julianCentury = 36525 * day
	if got := julianCentury / 1_000_000_000; got != Nanocentury {
		t.Errorf("century/1e9 = %v, Nanocentury = %v", got, Nanocentury)
	}
	if got := julianCentury / 1_000_000; got != Microcentury {
		t.Errorf("century/1e6 = %v, Microcentury = %v", got, Microcentury)
	}
}

func TestFriedmanIsHalfGregorianYear(t *testing.T) {
	// A mean Gregorian year is 365.2425 days = 31,556,952 seconds.
	if got := 2 * Friedman; got != 31556952*time.Second {
		t.Errorf("2 * Friedman = %v, want one mean Gregorian year", got)
	}
}

func TestMoochInZachs(t *testing.T) {
	if got := In(Mooch, Zach); got != 2.2 {
		t.Errorf("In(Mooch, Zach) = %v, want 2.2", got)
	}
}
