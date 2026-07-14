package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const startPoint = "20060102"

func isAfterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("некорректное правило повторения задачи")
	}
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	date, err := time.Parse(startPoint, dstart)
	if err != nil {
		return "", fmt.Errorf("неправильный формат даты")
	}

	rrule := strings.Fields(repeat)
	if len(rrule) == 0 {
		return "", fmt.Errorf("неправильно указано правило повторения задачи")
	}

	switch rrule[0] {
	case "y":
		return nextYearDate(now, date, rrule)

	case "d":
		return nextDayDate(now, date, rrule)

	default:
		return "", fmt.Errorf("неподдерживаемый формат")
	}
}

func nextYearDate(now time.Time, date time.Time, rrule []string) (string, error) {
	if len(rrule) != 1 {
		return "", fmt.Errorf("указан неверный формат")
	}

	for {
		date = date.AddDate(1, 0, 0)
		if !date.Before(now) {
			return date.Format(startPoint), nil
		}
	}
}

func nextDayDate(now time.Time, date time.Time, rrule []string) (string, error) {
	if len(rrule) != 2 {
		return "", fmt.Errorf("необходимо указать количество дней")
	}

	days, err := strconv.Atoi(rrule[1])
	if err != nil {
		return "", fmt.Errorf("необходимо указать количество дней в виде числа")
	}

	if days < 1 || days > 400 {
		return "", fmt.Errorf("необходимо указать количество дней от 1 до 400")
	}

	for {
		date = date.AddDate(0, 0, days)
		if !date.Before(now) {
			return date.Format(startPoint), nil
		}
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var (
		now time.Time
		err error
	)

	if nowStr == "" {
		now = time.Now()
		now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	} else {
		now, err = time.Parse(startPoint, nowStr)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "дата должна быть в формате ГГГГММДД",
			})
			return
		}
	}

	next, err := NextDate(now, date, repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.Write([]byte(next))
}
