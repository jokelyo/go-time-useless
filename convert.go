package utime

import "time"

// In returns d as a floating-point count of unit, the way d.Hours() does for
// time.Hour. In panics if unit is zero.
//
// The integer quotient and remainder are converted separately, so long
// durations keep their precision.
func In(d, unit time.Duration) float64 {
	if unit == 0 {
		panic("utime: In called with a zero unit")
	}
	q := d / unit
	r := d % unit
	return float64(q) + float64(r)/float64(unit)
}
