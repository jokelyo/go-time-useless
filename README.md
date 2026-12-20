# go-time-useless

[![Go Reference](https://pkg.go.dev/badge/github.com/jokelyo/go-time-useless.svg)](https://pkg.go.dev/github.com/jokelyo/go-time-useless)

Humorous units of time for Go, as plain `time.Duration` constants. Headlined by the Scaramucci (the Mooch) and the Zacharia.

## Installation

```go
import utime "github.com/jokelyo/go-time-useless"
```

```bash
go get github.com/jokelyo/go-time-useless
```

The package is named `utime`. Go tooling adds the alias for you.

## Why?

This patches a glaring hole in the otherwise well-written Go time library. Package `time` ships every unit from `Nanosecond` to `Hour` and then simply stops, leaving Go developers with no useless alternatives. Until now, teams have been forced to hand-roll `11 * 24 * time.Hour` and hope reviewers recognize it as a Mooch. `utime` closes this gap with production-grade, citation-backed precision.

## Usage

Every unit is a `time.Duration`, so it works anywhere the standard library expects one:

```go
time.Sleep(utime.Mooch)                     // sleep for one Scaramucci
deadline := time.Now().Add(2 * utime.Zach)  // two Zacharias from now
ctx, cancel := context.WithTimeout(ctx, utime.Microcentury)

utime.In(utime.Mooch, utime.Zach)           // 2.2
utime.Format(30*24*time.Hour, utime.Mooch)  // "2.73 Mooches"
utime.AddFriedman(time.Now())               // six calendar months from now, as always
```

## Units

| Constant | Exact value | What it is |
| --- | --- | --- |
| `Scaramucci`, `Mooch` | 11 days (950,400 s) | Anthony Scaramucci's tenure as White House Communications Director |
| `Zacharia`, `Zach` | 5 days (432,000 s) | Katie Zacharia's tenure as White House Press Secretary |
| `Shake` | 10 ns | Nuclear physics |
| `Jiffy` | 10 ms | One tick of a classic 100 Hz system timer |
| `Nanocentury` | 3.15576 s | One billionth of a Julian century, within 0.5% of π seconds |
| `Microcentury` | 52 min 35.76 s | One millionth of a Julian century; the length of a lecture |
| `Fortnight` | 14 days | The only serious unit here |
| `Clarke` | 1 day | Potrzebie system day |
| `Mingo` | 10 days | Potrzebie system month |
| `Cowznofski` | 100 days | Potrzebie system year |
| `Friedman` | 182.62125 days (15,778,476 s) | Six months: half a mean Gregorian year. Always in the future; see `AddFriedman` |

The New York second, the ohnosecond and the tatum have no numeric value, so they live only in the package docs.

## Official unit values

The political units are defined to the second by one counting rule: **inclusive calendar days in office, from 00:00:00 on the first day to 24:00:00 on the last, in `America/New_York`**.

| Unit | First day | Last day | Days | Seconds |
| --- | --- | --- | --- | --- |
| Scaramucci | 2017-07-21 | 2017-07-31 | 11 | 950,400 |
| Zacharia | 2026-10-12 | 2026-10-16 | 5 | 432,000 |

Both windows sit entirely inside Eastern Daylight Time and contain no leap second, so every day is exactly 86,400 seconds. One Mooch is exactly 2.2 Zacharias. The tests recompute both units from these dates with the `time` package.

Sources:

- [List of humorous units of measurement](https://en.wikipedia.org/wiki/List_of_humorous_units_of_measurement), Wikipedia
- [Anthony Scaramucci](https://en.wikipedia.org/wiki/Anthony_Scaramucci), Wikipedia
- [Katie Zacharia](https://en.wikipedia.org/wiki/Katie_Zacharia), Wikipedia

## License

[MIT No Attribution](LICENSE). Do whatever you like with it.
