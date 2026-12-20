package utime

import (
	"strconv"
	"strings"
	"time"
)

type unitName struct {
	singular, plural string
}

// names holds one canonical name per unit value. Aliases share a value, so
// Scaramucci prints as Mooch and Zacharia prints as Zach.
var names = map[time.Duration]unitName{
	Mooch:        {"Mooch", "Mooches"},
	Zach:         {"Zach", "Zachs"},
	Shake:        {"Shake", "Shakes"},
	Jiffy:        {"Jiffy", "Jiffies"},
	Nanocentury:  {"Nanocentury", "Nanocenturies"},
	Microcentury: {"Microcentury", "Microcenturies"},
	Fortnight:    {"Fortnight", "Fortnights"},
	Clarke:       {"Clarke", "Clarkes"},
	Mingo:        {"Mingo", "Mingos"},
	Cowznofski:   {"Cowznofski", "Cowznofskis"},
	Friedman:     {"Friedman", "Friedmans"},
}

// Format renders d as a count of unit, rounded to two decimal places, followed
// by the unit's name, for example "2.73 Mooches" or "1 Zach". If unit is not
// one of this package's units, Format returns d.String().
func Format(d, unit time.Duration) string {
	n, ok := names[unit]
	if !ok {
		return d.String()
	}
	s := strconv.FormatFloat(In(d, unit), 'f', 2, 64)
	s = trimZeros(s)
	if s == "1" || s == "-1" {
		return s + " " + n.singular
	}
	return s + " " + n.plural
}

// trimZeros removes trailing zeros and a trailing decimal point from a
// number formatted with a fixed two decimal places.
func trimZeros(s string) string {
	s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		return "0"
	}
	return s
}
