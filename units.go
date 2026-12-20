package utime

import "time"

// day is unexported because package time deliberately has no Day constant
// (calendar days vary with DST). Every day counted here is exactly 86,400 s.
const day = 24 * time.Hour

// Political units count inclusive calendar days in office, midnight to
// midnight in America/New_York. Neither window has a DST change or a leap
// second, so the values are exact.
const (
	// Scaramucci is Anthony Scaramucci's tenure as White House
	// Communications Director, 2017-07-21 through 2017-07-31: 950,400 s.
	// https://en.wikipedia.org/wiki/Anthony_Scaramucci
	Scaramucci time.Duration = 11 * day

	// Mooch is the common name for one Scaramucci.
	Mooch = Scaramucci

	// Zacharia is Katie Zacharia's tenure as White House Press Secretary,
	// 2026-10-12 through 2026-10-16: 432,000 s. One Mooch is 2.2 Zacharias.
	// https://en.wikipedia.org/wiki/Katie_Zacharia
	Zacharia time.Duration = 5 * day
)

// Scientific, computing and calendar units.
const (
	// Shake is 10 nanoseconds, from nuclear physics.
	Shake time.Duration = 10 * time.Nanosecond

	// Jiffy is one tick of a classic 100 Hz system timer. Real systems vary
	// from 1 to 10 ms.
	Jiffy time.Duration = 10 * time.Millisecond

	// Nanocentury is a billionth of a Julian century: 3.15576 s, within
	// 0.5% of pi seconds.
	Nanocentury time.Duration = 3155760 * time.Microsecond

	// Microcentury is a millionth of a Julian century: 52m35.76s, the
	// length of a lecture.
	Microcentury = 1000 * Nanocentury

	// Fortnight is 14 days.
	Fortnight time.Duration = 14 * day

	// Clarke is one day in the Potrzebie system.
	Clarke time.Duration = day

	// Mingo is 10 clarkes, the Potrzebie month.
	Mingo = 10 * Clarke

	// Cowznofski is 100 clarkes, the Potrzebie year.
	Cowznofski = 100 * Clarke

	// Friedman is six months: half a mean Gregorian year, 15,778,476 s.
	// It is always in the future; see [AddFriedman] for calendar dates.
	Friedman time.Duration = 15778476 * time.Second
)
