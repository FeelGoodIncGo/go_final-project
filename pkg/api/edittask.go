package api

import (
	"encoding/json"
	"errors"
	"go_final-project/pkg/db"
	"net/http"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "некорректный id",
		})
		return
	}

	ctx := r.Context()
	task, err := store.GetTask(ctx, id)
	if err != nil {
		if errors.Is(err, db.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "задача не найдена",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "внутренняя ошибка сервера",
		})
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "ошибка десериализации JSON: ",
		})
		return
	}

	if task.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "не указан id",
		})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "не указан заголовок задачи",
		})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "некорректное значение",
		})
		return
	}

	ctx := r.Context()
	if err := store.UpdateTask(ctx, &task); err != nil {
		if errors.Is(err, db.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "задача не найдена",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "внутренняя ошибка сервера",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{})
}
