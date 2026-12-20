package utime

import "time"

// AddFriedman returns t plus one Friedman: six calendar months, which is
// always in the future. It follows [time.Time.AddDate], so a date that does
// not exist rolls over (August 31 plus a Friedman is March 2 or 3).
func AddFriedman(t time.Time) time.Time {
	return t.AddDate(0, 6, 0)
}
