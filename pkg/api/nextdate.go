package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	nowOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return dateOnly.After(nowOnly)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("empty repeat rule")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid date format: %w", err)
	}

	parts := strings.Split(strings.TrimSpace(repeat), " ")
	if len(parts) == 0 {
		return "", fmt.Errorf("invalid repeat format")
	}

	rule := parts[0]

	switch rule {
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(DateFormat), nil

	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("missing interval for 'd' rule")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("invalid interval: %w", err)
		}
		if interval <= 0 || interval > 400 {
			return "", fmt.Errorf("interval must be between 1 and 400")
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(DateFormat), nil

	case "w":
		if len(parts) < 2 {
			return "", fmt.Errorf("missing days for 'w' rule")
		}
		return nextDateWeekday(date, now, parts[1])

	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("missing days for 'm' rule")
		}
		months := ""
		if len(parts) >= 3 {
			months = parts[2]
		}
		return nextDateMonth(date, now, parts[1], months)

	default:
		return "", fmt.Errorf("unsupported repeat format: %s", rule)
	}
}

func nextDateWeekday(dstart time.Time, now time.Time, daysStr string) (string, error) {
	dayStrs := strings.Split(daysStr, ",")
	var weekdays []int
	for _, dayStr := range dayStrs {
		day, err := strconv.Atoi(strings.TrimSpace(dayStr))
		if err != nil {
			return "", fmt.Errorf("invalid weekday: %s", dayStr)
		}
		if day < 1 || day > 7 {
			return "", fmt.Errorf("weekday must be between 1 and 7")
		}
		weekdays = append(weekdays, day)
	}

	validDays := make(map[int]bool)
	for _, wd := range weekdays {
		var goWeekday int
		if wd == 7 {
			goWeekday = 0
		} else {
			goWeekday = wd
		}
		validDays[goWeekday] = true
	}

	date := dstart
	maxIterations := 1000
	for i := 0; i < maxIterations; i++ {
		weekday := int(date.Weekday())
		if validDays[weekday] {
			if afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}
		date = date.AddDate(0, 0, 1)
	}

	return "", fmt.Errorf("could not find next date")
}

func nextDateMonth(dstart time.Time, now time.Time, daysStr string, monthsStr string) (string, error) {
	dayStrs := strings.Split(daysStr, ",")
	var days []int
	for _, dayStr := range dayStrs {
		dayStr = strings.TrimSpace(dayStr)
		day, err := strconv.Atoi(dayStr)
		if err != nil {
			return "", fmt.Errorf("invalid day: %s", dayStr)
		}
		if day != -2 && day != -1 && (day < 1 || day > 31) {
			return "", fmt.Errorf("day must be -2, -1, or between 1 and 31")
		}
		days = append(days, day)
	}

	var validMonths map[int]bool
	if monthsStr != "" {
		monthStrs := strings.Split(monthsStr, ",")
		validMonths = make(map[int]bool)
		for _, monthStr := range monthStrs {
			month, err := strconv.Atoi(strings.TrimSpace(monthStr))
			if err != nil {
				return "", fmt.Errorf("invalid month: %s", monthStr)
			}
			if month < 1 || month > 12 {
				return "", fmt.Errorf("month must be between 1 and 12")
			}
			validMonths[month] = true
		}
	}

	getLastDay := func(year int, month int) int {
		firstOfNextMonth := time.Date(year, time.Month(month+1), 1, 0, 0, 0, 0, time.UTC)
		lastDay := firstOfNextMonth.AddDate(0, 0, -1)
		return lastDay.Day()
	}

	isValidDate := func(date time.Time) bool {
		year := date.Year()
		month := int(date.Month())
		day := date.Day()

		if validMonths != nil && !validMonths[month] {
			return false
		}

		for _, d := range days {
			if d > 0 {
				if day == d {
					return true
				}
			} else if d == -1 {
				lastDay := getLastDay(year, month)
				if day == lastDay {
					return true
				}
			} else if d == -2 {
				lastDay := getLastDay(year, month)
				if lastDay >= 2 && day == lastDay-1 {
					return true
				}
			}
		}
		return false
	}

	date := dstart
	maxIterations := 10000
	for i := 0; i < maxIterations; i++ {
		if isValidDate(date) {
			if afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}
		date = date.AddDate(0, 0, 1)
	}

	return "", fmt.Errorf("could not find next date")
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeatStr := r.FormValue("repeat")

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid now date: %v", err), http.StatusBadRequest)
			return
		}
	}

	nextDate, err := NextDate(now, dateStr, repeatStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, nextDate)
}
