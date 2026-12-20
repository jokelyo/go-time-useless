package utime

import (
	"testing"
	"time"
)

func TestAddFriedman(t *testing.T) {
	tests := []struct {
		in, want time.Time
	}{
		{time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC), time.Date(2026, 7, 15, 9, 0, 0, 0, time.UTC)},
		{time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC), time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC)},
		{time.Date(2027, 8, 31, 0, 0, 0, 0, time.UTC), time.Date(2028, 3, 2, 0, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		if got := AddFriedman(tt.in); !got.Equal(tt.want) {
			t.Errorf("AddFriedman(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestAddFriedmanIsAlwaysInTheFuture(t *testing.T) {
	now := time.Now()
	if !AddFriedman(now).After(now) {
		t.Error("a Friedman is supposed to be six months in the future")
	}
}
