package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/radayka/go_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if err := validateID(id); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeDBError(w, err)
		return
	}

	writeJSON(w, task, http.StatusOK)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&task); err != nil {
		writeError(
			w,
			"Некорректный JSON",
			http.StatusBadRequest,
		)
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(
			w,
			"Запрос должен содержать один JSON-объект",
			http.StatusBadRequest,
		)
		return
	}

	if err := validateID(task.ID); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := validateTask(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeDBError(w, err)
		return
	}

	writeJSON(w, struct{}{}, http.StatusOK)
}

func validateID(id string) error {
	if id == "" {
		return fmt.Errorf("не указан идентификатор задачи")
	}

	number, err := strconv.ParseInt(id, 10, 64)

	if err != nil || number <= 0 {
		return fmt.Errorf("некорректный идентификатор задачи")
	}

	return nil
}
