package api

import (
	"errors"
	"fmt"
	"go_final-project/pkg/db"
	"net/http"
	"strconv"
)

func parseID(r *http.Request) (int64, error) {
	idStr := r.FormValue("id")
	if idStr == "" {
		return 0, fmt.Errorf("не указан id")
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("некорректный id")
	}
	return id, nil
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "некорректный id",
		})
		return
	}

	ctx := r.Context()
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
}
