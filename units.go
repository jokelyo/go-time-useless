package utime

import "time"

// day is deliberately unexported. Package time leaves out a Day constant
// because calendar days vary with daylight saving time. Every day counted in
// this package falls on a date with no clock change, so here a day is exactly
// 86,400 seconds.
const day = 24 * time.Hour

// Political units.
//
// Each is defined by one counting rule: inclusive calendar days in office,
// from 00:00:00 on the first day to 24:00:00 on the last, in the White
// House's time zone (America/New_York). Neither window contains a daylight
// saving change or a leap second, so the values are exact.
const (
	// Scaramucci is the tenure of Anthony Scaramucci as White House
	// Communications Director, 2017-07-21 through 2017-07-31 inclusive:
	// 11 days, exactly 950,400 seconds.
	//
	// https://en.wikipedia.org/wiki/Anthony_Scaramucci
	Scaramucci time.Duration = 11 * day

	// Mooch is the common name for one Scaramucci.
	Mooch = Scaramucci

	// Zacharia is the tenure of Katie Zacharia as White House Press
	// Secretary, 2026-10-12 through 2026-10-16 inclusive: 5 days, exactly
	// 432,000 seconds. One Mooch is exactly 2.2 Zacharias.
	//
	// https://en.wikipedia.org/wiki/Katie_Zacharia
	Zacharia time.Duration = 5 * day

	// Zach is the short name for one Zacharia.
	Zach = Zacharia
)

// Scientific, computing and calendar units.
const (
	// Shake is 10 nanoseconds, a unit used in nuclear physics.
	Shake time.Duration = 10 * time.Nanosecond

	// Jiffy is one tick of the system timer interrupt. Its real length
	// varies by system from 1 to 10 milliseconds; this package uses the
	// classic 100 Hz tick.
	Jiffy time.Duration = 10 * time.Millisecond

	// Nanocentury is one billionth of a Julian century (36,525 days):
	// exactly 3.15576 seconds, within half a percent of pi seconds.
	Nanocentury time.Duration = 3155760 * time.Microsecond

	// Microcentury is one millionth of a Julian century: exactly
	// 52 minutes 35.76 seconds, the traditional length of a lecture.
	Microcentury = 1000 * Nanocentury

	// Fortnight is 14 days.
	Fortnight time.Duration = 14 * day

	// Clarke is one day, the base time unit of the Potrzebie system.
	Clarke time.Duration = day

	// Mingo is 10 clarkes, the month of the Potrzebie system.
	Mingo = 10 * Clarke

	// Cowznofski is 100 clarkes, the year of the Potrzebie system.
	Cowznofski = 100 * Clarke

	// Friedman is six months, as a duration: half a mean Gregorian year
	// (365.2425 days), which is 182.62125 days or exactly 15,778,476
	// seconds. A Friedman is always six months in the future; use
	// [AddFriedman] to move a calendar date.
	Friedman time.Duration = 15778476 * time.Second
)
