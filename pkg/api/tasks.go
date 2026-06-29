package api

import(
	"net/http"
	"strconv"
	"encoding/json"
	"time"
	"go-sprint13-14-diplom/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func getTasksHandler(wrt http.ResponseWriter, req *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		writeJson(wrt, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJson(wrt, TasksResp{
		Tasks: tasks,
	},http.StatusOK)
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
	defer req.Body.Close()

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