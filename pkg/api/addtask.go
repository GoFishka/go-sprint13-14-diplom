package api

import (
	"encoding/json"
	"net/http"
	"fmt"
	"time"
	"go-sprint13-14-diplom/pkg/db"
)

var task db.Task

func writeJsonError(wrt http.ResponseWriter, data string, statusCode int) {
	jsonData := map[string]string{"error" : data}

	writeJson(wrt, jsonData, statusCode)
}

func writeJson(wrt http.ResponseWriter, data any, statusCode int) {
	jsonData, err := json.Marshal(data)

	if err != nil {
		statusCode = http.StatusInternalServerError
		jsonData = []byte(fmt.Sprintf("{\"error\": \"%s\"}", err.Error()))
	}

	if statusCode == 0 {
		statusCode = http.StatusOK
	}

	wrt.Header().Set("Content-Type","application/json; charset=UTF-8")
	wrt.WriteHeader(statusCode)
	wrt.Write(jsonData)
}


func checkDate(task *db.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return err
	}

	if afterNow(now,t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(DateFormat)
		} else {
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = next
		}
	}

	return nil
}


func addTaskHandler(wrt http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()
	err := json.NewDecoder(req.Body).Decode(&task)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJsonError(wrt, "Title is empty", http.StatusBadRequest)
		return
	}

	if err = checkDate(&task); err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	lastInsertedID, err := db.AddTask(&task)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(wrt, map[string]int64{"id" : lastInsertedID}, http.StatusOK)
}