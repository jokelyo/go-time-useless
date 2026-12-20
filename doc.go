// Package utime extends the standard time package with humorous units of time.
//
//	import utime "github.com/jokelyo/go-time-useless"
//
// Every unit is a plain [time.Duration] constant, so it works anywhere the
// standard library expects a duration:
//
//	time.Sleep(utime.Mooch)
//	deadline := time.Now().Add(2 * utime.Zacharia)
//
// [In] converts a duration into a count of any unit, [Format] renders it with
// the unit's name, and [AddFriedman] handles the one unit that is always six
// months in the future.
//
// Most units come from Wikipedia's list of humorous units of measurement:
// https://en.wikipedia.org/wiki/List_of_humorous_units_of_measurement
package utime
