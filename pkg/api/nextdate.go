package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

// NextDate возвращает следующую дату после now по правилу repeat.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("repeat is empty")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")

	switch parts[0] {

	case "d":
    if len(parts) < 2 {
        return "", fmt.Errorf("invalid format: d requires interval")
    }
    interval, err := strconv.Atoi(parts[1])
    if err != nil {
        return "", fmt.Errorf("invalid interval: %s", parts[1])
    }
    if interval < 1 || interval > 400 {
        return "", fmt.Errorf("interval out of range: %d", interval)
    }
    for {
        date = date.AddDate(0, 0, interval)
        if date.After(now) {
            break
        }
    }

case "y":
    for {
        date = date.AddDate(1, 0, 0)
        if date.After(now) {
            break
        }
    }

	case "w":
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid format: w requires weekdays")
		}
		var allowed [8]bool
		for _, s := range strings.Split(parts[1], ",") {
			d, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || d < 1 || d > 7 {
				return "", fmt.Errorf("invalid weekday: %s", s)
			}
			allowed[d] = true
		}
		for {
			date = date.AddDate(0, 0, 1)
			wd := int(date.Weekday())
			if wd == 0 {
				wd = 7
			}
			if date.After(now) && allowed[wd] {
				break
			}
		}

	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid format: m requires days")
		}
		var days [32]bool
		var negOne, negTwo bool
		for _, s := range strings.Split(parts[1], ",") {
			d, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil {
				return "", fmt.Errorf("invalid day: %s", s)
			}
			switch {
			case d == -1:
				negOne = true
			case d == -2:
				negTwo = true
			case d >= 1 && d <= 31:
				days[d] = true
			default:
				return "", fmt.Errorf("invalid day: %d", d)
			}
		}
		var months [13]bool
		if len(parts) >= 3 {
			for _, s := range strings.Split(parts[2], ",") {
				m, err := strconv.Atoi(strings.TrimSpace(s))
				if err != nil || m < 1 || m > 12 {
					return "", fmt.Errorf("invalid month: %s", s)
				}
				months[m] = true
			}
		} else {
			for i := 1; i <= 12; i++ {
				months[i] = true
			}
		}
		for {
			date = date.AddDate(0, 0, 1)
			if !date.After(now) || !months[int(date.Month())] {
				continue
			}
			d := date.Day()
			last := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
			if (negOne && d == last) || (negTwo && d == last-1) || days[d] {
				break
			}
		}

	default:
		return "", fmt.Errorf("unsupported repeat format: %s", repeat)
	}

	return date.Format(DateFormat), nil
}
