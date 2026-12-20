package utime

import (
	"math"
	"testing"
	"time"
)

func TestIn(t *testing.T) {
	tests := []struct {
		d, unit time.Duration
		want    float64
	}{
		{Mooch, Mooch, 1},
		{0, Mooch, 0},
		{-Mooch, Mooch, -1},
		{30 * day, Mooch, 30.0 / 11},
		{time.Hour, Microcentury, 3600 / 3155.76},
		{Fortnight, Zacharia, 2.8},
		{time.Duration(math.MaxInt64), Shake, float64(math.MaxInt64) / 10},
	}
	for _, tt := range tests {
		got := In(tt.d, tt.unit)
		if math.Abs(got-tt.want) > 1e-12*math.Max(1, math.Abs(tt.want)) {
			t.Errorf("In(%v, %v) = %v, want %v", tt.d, tt.unit, got, tt.want)
		}
	}
}

func TestInZeroUnitPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("In with a zero unit did not panic")
		}
	}()
	In(time.Second, 0)
}
