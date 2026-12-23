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
		writeError(w, err.Error())
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, task)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&task); err != nil {
		writeError(w, "Некорректный JSON: "+err.Error())
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, "Запрос должен содержать один JSON-объект")
		return
	}

	if err := validateID(task.ID); err != nil {
		writeError(w, err.Error())
		return
	}

	if err := validateTask(&task); err != nil {
		writeError(w, err.Error())
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, struct{}{})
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
