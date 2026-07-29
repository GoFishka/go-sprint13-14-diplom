package api

import (
	"encoding/json"
	"fmt"
	"go-sprint13-14-diplom/pkg/db"
	"go-sprint13-14-diplom/pkg/settings"
	"log"
	"net/http"
	"strconv"
	"time"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

var task db.Task

func writeJsonError(wrt http.ResponseWriter, data string, statusCode int) {
	jsonData := map[string]string{"error": data}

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

	wrt.Header().Set("Content-Type", "application/json; charset=UTF-8")
	wrt.WriteHeader(statusCode)
	_, err = wrt.Write(jsonData)
	if err != nil {
		log.Printf("Error writing JSON response: %v\n", err)
	}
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

	if afterNow(now, t) {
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

	writeJson(wrt, map[string]int64{"id": lastInsertedID}, http.StatusOK)
}

func getTasksHandler(wrt http.ResponseWriter, req *http.Request) {
	search := req.URL.Query().Get("search")
	dateStr := ""
	if len(search) > 9 {
		dateStr = search[:10]
		date, err := time.Parse("02.01.2006", dateStr)
		if err == nil {
			dateStr = date.Format(DateFormat)
			search = search[10:]
		}
	}

	tasks, err := db.Tasks(settings.DefaultTaskLimit, search, dateStr)

	if err != nil {
		writeJson(wrt, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJson(wrt, TasksResp{
		Tasks: tasks,
	}, http.StatusOK)
}

func getTaskHandler(wrt http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")

	if id == "" {
		writeJsonError(wrt, "id is empty", http.StatusBadRequest)
		return
	}

	idnumber, err := strconv.Atoi(id)

	if err != nil || idnumber < 1 {
		writeJsonError(wrt, "id is invalid format", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(wrt, task, http.StatusOK)
}

func updateTaskHandler(wrt http.ResponseWriter, req *http.Request) {

	err := json.NewDecoder(req.Body).Decode(&task)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusInternalServerError)
		return
	}

	if task.Title == "" {
		writeJsonError(wrt, "Title is empty", http.StatusBadRequest)
		return
	}

	if err = checkDate(&task); err != nil {
		writeJsonError(wrt, "Title is empty", http.StatusBadRequest)
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		writeJsonError(wrt, "Task not found", http.StatusBadRequest)
		return
	}

	writeJson(wrt, map[string]any{}, http.StatusOK)
}

func doneTaskHandler(wrt http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	id := req.FormValue("id")
	task, err := db.GetTask(id)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
	}

	if task.Repeat == "" {
		err = db.DeleteTask(task.ID)
		if err != nil {
			writeJsonError(wrt, err.Error(), http.StatusBadRequest)
			return
		}
		writeJson(wrt, map[string]any{}, http.StatusOK)
		return
	}

	date, err := NextDate(time.Now(), task.Date, task.Repeat)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	err = db.UpdateDate(date, task.ID)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	writeJson(wrt, map[string]any{}, http.StatusOK)
}

func deleteTaskHandler(wrt http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	id := req.FormValue("id")

	err := db.DeleteTask(id)

	if err != nil {
		writeJsonError(wrt, err.Error(), http.StatusBadRequest)
		return
	}

	writeJson(wrt, map[string]any{}, http.StatusOK)
}
