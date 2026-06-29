package api

import (
	"fmt"
	"errors"
	"time"
	"net/http"
	"strings"
	"slices"
	"strconv"
)


func afterNow(date, now time.Time) bool {
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	return date.After(now)
}


func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	date, err := time.Parse(DateFormat, dstart)

	if err != nil {
		return "", fmt.Errorf("Wrong date format: %s. Error: %w", dstart, err)
	}

	if repeat == "" {
		return "", errors.New("Repeat is empty")
	}

	//d - from days, y - every year, w - current days of week, m - current days of month 
	//arPeriod := []string{"d","y","w","m"}
	arPeriod := []string{"d","y"}

	period := strings.Split(repeat, " ")

	if !slices.Contains(arPeriod, period[0]) {
		return "", fmt.Errorf("Wrong period: %s", period[0])
	}

	switch period[0] {
		case "d":
			if (len(period) < 2) {
				return "", errors.New("Interval must be in 1 to 400")
			}

			interval, err := strconv.Atoi(period[1])
			if err != nil {
				return "", fmt.Errorf("Wrong day interval: %s. Error: %w", period[1], err)
			}

			if interval < 1 || interval > 400 {
				return "", errors.New("Interval must be in 1 to 400")
			}

			for {
				date = date.AddDate(0, 0, interval)
				if afterNow(date, now) {
					break
				}
			}

		case "y":
			for {
				date = date.AddDate(1, 0, 0)
				if afterNow(date, now) {
					break
				}
			}
	}

	return date.Format(DateFormat), nil
}

func nextDayHandler(wrt http.ResponseWriter, req *http.Request) {
	
	now := time.Now()
	var err error
	getNow := req.FormValue("now")

	if getNow != "" {
		now, err = time.Parse(DateFormat, getNow)
		if err != nil {
			http.Error(wrt, err.Error(), http.StatusBadRequest)
			return
		}
	}

	nD, err := NextDate(now, req.FormValue("date"), req.FormValue("repeat"))
	
	if err != nil {
		http.Error(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	wrt.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	wrt.WriteHeader(http.StatusOK)
	wrt.Write([]byte(nD))
}