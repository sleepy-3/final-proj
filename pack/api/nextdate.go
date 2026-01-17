package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat is empty")
	}
	dateParse, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", errors.New("cant to parse date")
	}
	repeatOnSymbol := strings.Split(repeat, " ")

	switch repeatOnSymbol[0] {
	case "y":
		for {
			dateParse = dateParse.AddDate(1, 0, 0)
			if dateParse.After(now) {
				return dateParse.Format(dateFormat), nil
			}
		}
	case "d":
		if len(repeatOnSymbol) < 2 {
			return "", errors.New("count is wrong")
		}

		countOfDays, err := strconv.Atoi(repeatOnSymbol[1])
		if err != nil {
			return "", errors.New("cant to convert days into int")
		}
		if countOfDays < 1 || countOfDays > 400 {
			return "", errors.New("count is wrong")
		}
		for {
			dateParse = dateParse.AddDate(0, 0, countOfDays)
			if dateParse.After(now) {
				break
			}
		}
		return dateParse.Format(dateFormat), nil
	default:
		return "", errors.New("uncorrect symbol")
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		// return
	}
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	nowTime, err := time.Parse(dateFormat, r.FormValue("now"))
	if err != nil {
		writeJson(w, map[string]any{"error": "cant to parse date"}, http.StatusBadRequest)
		return
	}

	nextdate, err := NextDate(nowTime, date, repeat)
	if err != nil {
		writeJson(w, map[string]any{"error": "cant to calculate date"}, http.StatusBadRequest)
		return
	}

	next, err := strconv.Atoi(nextdate)
	if err != nil {
		writeJson(w, map[string]any{"error": "cant to conv to int"}, http.StatusBadRequest)
		return
	}

	writeJson(w, next, http.StatusOK)
}
