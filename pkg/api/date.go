package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

var emptyArgumentError = errors.New("Repeat is empty")
var unknownFormatError = errors.New("Unknown format")
var invalidArgumentsError = errors.New("Invalid arguments")

var ProjectTimestampPattern = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", emptyArgumentError
	}

	var parts = strings.Split(repeat, " ")

	previousTime, err := time.Parse(ProjectTimestampPattern, dstart)
	if err != nil {
		return "", err
	}

	if parts[0] == "y" {
		if len(parts) != 1 {
			return "", invalidArgumentsError
		}
		return nextYearDate(now, previousTime)
	}

	if parts[0] == "d" {
		if len(parts) != 2 {
			return "", invalidArgumentsError
		}
		return nextDayDate(now, previousTime, parts[1])
	}

	if parts[0] == "m" {
		if len(parts) > 3 {
			return "", invalidArgumentsError
		}
		var repeatMonths = ""
		if len(parts) == 3 {
			repeatMonths = parts[2]
		}
		return nextMonthDate(now, previousTime, parts[1], repeatMonths)
	}

	if parts[0] == "w" {
		if len(parts) != 2 {
			return "", invalidArgumentsError
		}
		return nextWeekDate(now, previousTime, parts[1])
	}

	return "", unknownFormatError
}

func nextDayDate(now time.Time, dstart time.Time, repeatDays string) (string, error) {
	days, err := strconv.Atoi(repeatDays)
	if err != nil {
		return "", err
	}
	if days > 400 || days <= 0 {
		return "", invalidArgumentsError
	}

	result := dstart.AddDate(0, 0, days)

	for result.Before(now) {
		result = result.AddDate(0, 0, days)
	}

	return result.Format(ProjectTimestampPattern), nil
}

func nextYearDate(now time.Time, dstart time.Time) (string, error) {
	result := dstart.AddDate(1, 0, 0)

	for result.Before(now) {
		result = result.AddDate(1, 0, 0)
	}

	return result.Format(ProjectTimestampPattern), nil
}

func nextWeekDate(now time.Time, dstart time.Time, repeatWeekDays string) (string, error) {
	return "", errors.New("TODO")
}

func nextMonthDate(now time.Time, dstart time.Time, repeatMonthDays string, repeatMonths string) (string, error) {
	return "", errors.New("TODO")
}
