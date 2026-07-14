package api

import (
	"errors"
	"go_final-project/pkg/db"
	"net/http"
	"time"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "неправильный метод",
		})
		return
	}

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

	if task.Repeat == "" {
		if err := store.DeleteTask(ctx, id); err != nil {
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
		return
	}
	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "неправильная дата: ",
		})
		return
	}

	if next == now.Format(startPoint) {
		next, err = NextDate(now.AddDate(0, 0, 1), task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "неправильная дата: ",
			})
			return
		}
	}
	if err := store.UpdateDate(ctx, next, id); err != nil {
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
