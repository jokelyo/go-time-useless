// Package utime extends the standard time package with humorous units of time.
//
//	import utime "github.com/jokelyo/go-time-useless"
//
// Every unit with a numeric value is a plain [time.Duration] constant, so it
// works anywhere the standard library expects a duration:
//
//	time.Sleep(utime.Mooch)
//	deadline := time.Now().Add(2 * utime.Zach)
//
// [In] converts a duration into a count of any unit, [Format] renders it with
// the unit's name, and [AddFriedman] handles the one unit that is always six
// months in the future.
//
// Most units come from Wikipedia's list of humorous units of measurement:
// https://en.wikipedia.org/wiki/List_of_humorous_units_of_measurement
//
// Units without a numeric value are documented here and nowhere else:
//
//   - New York second: the interval between a traffic light turning green
//     and the cab behind you honking (Terry Pratchett, Lords and Ladies).
//   - Ohnosecond: the moment after you realize you have made a terrible
//     mistake.
//   - Tatum: the lowest regular pulse a listener infers from the timing of
//     musical events, named after the pianist Art Tatum.
package utime
