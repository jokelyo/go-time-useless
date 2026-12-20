package utime_test

import (
	"fmt"
	"time"

	utime "github.com/jokelyo/go-time-useless"
)

func ExampleIn() {
	fmt.Println(utime.In(utime.Mooch, utime.Zacharia))
	// Output: 2.2
}

func ExampleFormat() {
	tenure := 30 * 24 * time.Hour
	fmt.Println(utime.Format(tenure, utime.Mooch))
	fmt.Println(utime.Format(time.Hour, utime.Microcentury))
	// Output:
	// 2.73 Mooches
	// 1.14 Microcenturies
}

func ExampleAddFriedman() {
	t := time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC)
	fmt.Println(utime.AddFriedman(t).Format(time.DateOnly))
	// Output: 2027-06-19
}

func Example() {
	deadline := time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC).Add(utime.Zacharia)
	fmt.Println(deadline.Format(time.DateOnly))
	fmt.Println(utime.Mooch)
	// Output:
	// 2026-10-17
	// 264h0m0s
}
