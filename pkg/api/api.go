package api

import (
	"go_final-project/pkg/db"

	"github.com/go-chi/chi/v5"
)

var store *db.SchedulerDB

func Init(r chi.Router, s *db.SchedulerDB) {
	store = s

	r.Route("/api", func(r chi.Router) {
		r.Get("/nextdate", nextDateHandler)
		r.Route("/task", func(r chi.Router) {
			r.Get("/", getTaskHandler)
			r.Post("/", addTaskHandler)
			r.Put("/", updateTaskHandler)
			r.Delete("/", deleteTaskHandler)
		})
		r.Get("/tasks", tasksHandler)
		r.Post("/task/done", doneTaskHandler)
	})
}
