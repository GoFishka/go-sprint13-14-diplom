package api

import (
	"github.com/go-chi/chi/v5"
)

const DateFormat = "20060102"

func Init(chiR *chi.Mux) {
	chiR.Get("/api/nextdate", nextDayHandler)
	chiR.Post("/api/task", addTaskHandler)
	chiR.Get("/api/task", getTaskHandler)
	chiR.Put("/api/task", updateTaskHandler)
	chiR.Get("/api/tasks", getTasksHandler)
	chiR.Post("/api/task/done", doneTaskHandler)
	chiR.Delete("/api/task", deleteTaskHandler)
}
