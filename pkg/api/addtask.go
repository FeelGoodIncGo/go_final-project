package api

import (
	"encoding/json"
	"fmt"
	"go_final-project/pkg/db"
	"log"
	"net/http"
	"time"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ошибка сериализации JSON: %v", err)
	}
}

func checkDate(task *db.Task) error {
	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if task.Date == "" {
		task.Date = now.Format(startPoint)
	}

	date, err := time.Parse(startPoint, task.Date)
	if err != nil {
		return fmt.Errorf("дата должна быть в формате ГГГГММДД")
	}

	var next string

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if date.Before(now) {
		if task.Repeat == "" {
			task.Date = now.Format(startPoint)
		} else {
			task.Date = next
		}
	}

	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "ошибка десериализации JSON",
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
	id, err := store.AddTask(ctx, &task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "ошибка добавления задачи: " + err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]int64{
		"id": id,
	})
}
