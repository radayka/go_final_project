package api

import (
	"net/http"
	"time"

	"github.com/radayka/go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)

		writeError(
			w,
			"Метод не поддерживается",
			http.StatusMethodNotAllowed,
		)
		return
	}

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

	if task.Repeat == "" {
		err = db.DeleteTask(id)
	} else {
		next, nextErr := NextDate(
			time.Now(),
			task.Date,
			task.Repeat,
		)

		if nextErr != nil {
			writeInternalError(w, nextErr)
			return
		}

		err = db.UpdateDate(next, id)
	}

	if err != nil {
		writeDBError(w, err)
		return
	}

	writeJSON(w, struct{}{}, http.StatusOK)
}
