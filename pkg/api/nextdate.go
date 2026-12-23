package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid start date: %w", err)
	}

	parts := strings.Fields(repeat)

	if len(parts) == 0 {
		return "", fmt.Errorf("repeat rule is empty")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid daily repeat rule")
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", fmt.Errorf("daily interval must be between 1 and 400")
		}

		for {
			date = date.AddDate(0, 0, interval)

			if afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("invalid yearly repeat rule")
		}

		for {
			date = date.AddDate(1, 0, 0)

			if afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

	case "w":
		return nextWeeklyDate(now, date, parts)

	case "m":
		return nextMonthlyDate(now, date, parts)

	default:
		return "", fmt.Errorf("unsupported repeat rule: %s", parts[0])
	}
}

func afterNow(date, now time.Time) bool {
	return date.Format(DateFormat) > now.Format(DateFormat)
}

func nextWeeklyDate(
	now time.Time,
	date time.Time,
	parts []string,
) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid weekly repeat rule")
	}

	weekdays, err := parseNumbers(parts[1], 1, 7, false)
	if err != nil {
		return "", err
	}

	date = latestDate(date, now)

	for {
		date = date.AddDate(0, 0, 1)

		weekday := int(date.Weekday())

		if weekday == 0 {
			weekday = 7
		}

		if weekdays[weekday] {
			return date.Format(DateFormat), nil
		}
	}
}

func nextMonthlyDate(
	now time.Time,
	date time.Time,
	parts []string,
) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", fmt.Errorf("invalid monthly repeat rule")
	}

	days, err := parseNumbers(parts[1], 1, 31, true)
	if err != nil {
		return "", err
	}

	months := make(map[int]bool)

	if len(parts) == 3 {
		months, err = parseNumbers(parts[2], 1, 12, false)
		if err != nil {
			return "", err
		}
	} else {
		for month := 1; month <= 12; month++ {
			months[month] = true
		}
	}

	date = latestDate(date, now)

	// A 400-year Gregorian calendar cycle guarantees
	// that impossible rules will not cause an infinite loop.
	limit := date.AddDate(400, 0, 0)

	for date.Before(limit) {
		date = date.AddDate(0, 0, 1)

		if !months[int(date.Month())] {
			continue
		}

		day := date.Day()
		lastDay := daysInMonth(date)

		if days[day] ||
			(days[-1] && day == lastDay) ||
			(days[-2] && day == lastDay-1) {
			return date.Format(DateFormat), nil
		}
	}

	return "", fmt.Errorf("no valid date for monthly repeat rule")
}

func parseNumbers(
	value string,
	min int,
	max int,
	allowNegative bool,
) (map[int]bool, error) {
	result := make(map[int]bool)

	for _, part := range strings.Split(value, ",") {
		number, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid number: %s", part)
		}

		if allowNegative && (number == -1 || number == -2) {
			result[number] = true
			continue
		}

		if number < min || number > max {
			return nil, fmt.Errorf("number out of range: %d", number)
		}

		result[number] = true
	}

	return result, nil
}

func latestDate(date, now time.Time) time.Time {
	if afterNow(now, date) {
		return time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			0, 0, 0, 0,
			time.UTC,
		)
	}

	return date
}

func daysInMonth(date time.Time) int {
	return time.Date(
		date.Year(),
		date.Month()+1,
		0,
		0, 0, 0, 0,
		date.Location(),
	).Day()
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	now := time.Now()

	nowValue := r.FormValue("now")

	if nowValue != "" {
		parsedNow, err := time.Parse(DateFormat, nowValue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		now = parsedNow
	}

	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	fmt.Fprint(w, nextDate)
}
