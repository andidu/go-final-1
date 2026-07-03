package api

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andidu/go-final-1/pkg/util"
)

var emptyArgumentError = errors.New("Repeat is empty")
var unknownFormatError = errors.New("Unknown format")
var invalidArgumentsError = errors.New("Invalid arguments")

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", emptyArgumentError
	}

	var parts = strings.Split(repeat, " ")

	previousTime, err := time.Parse(util.ProjectTimestampPattern, dstart)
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

	return result.Format(util.ProjectTimestampPattern), nil
}

func nextYearDate(now time.Time, dstart time.Time) (string, error) {
	result := dstart.AddDate(1, 0, 0)

	for result.Before(now) {
		result = result.AddDate(1, 0, 0)
	}

	return result.Format(util.ProjectTimestampPattern), nil
}

func nextWeekDate(now time.Time, dstart time.Time, repeatWeekDays string) (string, error) {
	daysRaw := strings.Split(repeatWeekDays, ",")
	days := make([]int, len(daysRaw))
	for index, day := range daysRaw {
		dayParsed, err := strconv.Atoi(day)
		if err != nil {
			return "", err
		}
		if dayParsed < 1 || dayParsed > 7 {
			return "", invalidArgumentsError
		}
		days[index] = dayParsed % 7 // cast to sunday[0]-saturday[6] week
	}

	// Since we don't care about exact intervals like in days/years, we can start with the latest time
	result := now.AddDate(0, 0, 1)
	if dstart.After(now) {
		result = dstart.AddDate(0, 0, 1)
	}

	for true {
		resultWeekday := int(result.Weekday())
		if slices.Contains(days, resultWeekday) {
			break
		}
		result = result.AddDate(0, 0, 1)
	}

	return result.Format(util.ProjectTimestampPattern), nil
}

func nextMonthDate(now time.Time, dstart time.Time, repeatMonthDays string, repeatMonths string) (string, error) {
	daysRaw := strings.Split(repeatMonthDays, ",")
	days := make([]int, len(daysRaw))
	//compute "anti" days here too to avoid recomputing them in for
	antiDays31 := make([]int, len(daysRaw))
	antiDays30 := make([]int, len(daysRaw))
	antiDays29 := make([]int, len(daysRaw))
	antiDays28 := make([]int, len(daysRaw))
	for index, day := range daysRaw {
		dayParsed, err := strconv.Atoi(day)
		if err != nil {
			return "", err
		}
		if dayParsed == 0 || dayParsed > 31 || dayParsed < -2 {
			return "", invalidArgumentsError
		}
		days[index] = dayParsed
		antiDays31[index] = dayParsed + 32
		antiDays30[index] = dayParsed + 31
		antiDays29[index] = dayParsed + 30
		antiDays28[index] = dayParsed + 29
	}

	var months []int = nil

	if repeatMonths != "" {
		monthsRaw := strings.Split(repeatMonths, ",")
		months = make([]int, len(monthsRaw))
		for index, month := range monthsRaw {
			monthParsed, err := strconv.Atoi(month)
			if err != nil {
				return "", err
			}
			if monthParsed < 1 || monthParsed > 12 {
				return "", invalidArgumentsError
			}
			months[index] = monthParsed
		}
	}

	result := now.AddDate(0, 0, 1)
	if dstart.After(now) {
		result = dstart.AddDate(0, 0, 1)
	}
	for true {
		resultMonthday := result.Day()
		resultMonth := int(result.Month())

		// check positive monthdays:
		if (months == nil || slices.Contains(months, resultMonth)) && slices.Contains(days, resultMonthday) {
			break
		}

		// check negative monthdays:
		t := time.Date(result.Year(), result.Month(), 32, 0, 0, 0, 0, time.UTC)
		daysInMonth := 32 - t.Day()
		var antiDays []int
		switch daysInMonth {
		case 31:
			antiDays = antiDays31
		case 30:
			antiDays = antiDays30
		case 29:
			antiDays = antiDays29
		default:
			antiDays = antiDays28
		}

		if (months == nil || slices.Contains(months, resultMonth)) && slices.Contains(antiDays, resultMonthday) {
			break
		}
		result = result.AddDate(0, 0, 1)
	}

	return result.Format(util.ProjectTimestampPattern), nil
}
