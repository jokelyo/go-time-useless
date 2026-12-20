package utime

import (
	"testing"
	"time"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		d, unit time.Duration
		want    string
	}{
		{30 * day, Mooch, "2.73 Mooches"},
		{Mooch, Scaramucci, "1 Mooch"},
		{Zacharia, Zacharia, "1 Zacharia"},
		{Mooch, Zacharia, "2.2 Zacharias"},
		{0, Fortnight, "0 Fortnights"},
		{-Mooch, Mooch, "-1 Mooch"},
		{-time.Nanosecond, Mooch, "0 Mooches"},
		{time.Microsecond, Shake, "100 Shakes"},
		{time.Second, Jiffy, "100 Jiffies"},
		{time.Hour, Microcentury, "1.14 Microcenturies"},
		{2 * Friedman, Friedman, "2 Friedmans"},
		{90 * time.Minute, time.Hour, "1h30m0s"},
	}
	for _, tt := range tests {
		if got := Format(tt.d, tt.unit); got != tt.want {
			t.Errorf("Format(%v, %v) = %q, want %q", tt.d, tt.unit, got, tt.want)
		}
	}
}

func TestEveryUnitHasAName(t *testing.T) {
	for _, u := range []time.Duration{
		Scaramucci, Mooch, Zacharia, Shake, Jiffy, Nanocentury,
		Microcentury, Fortnight, Clarke, Mingo, Cowznofski, Friedman,
	} {
		if _, ok := names[u]; !ok {
			t.Errorf("no name for unit %v", u)
		}
	}
}
