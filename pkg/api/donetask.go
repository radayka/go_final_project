package api

import (
	"net/http"
	"time"

	"github.com/radayka/go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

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

	if task.Repeat == "" {
		err = db.DeleteTask(id)
	} else {
		var next string

		next, err = NextDate(
			time.Now(),
			task.Date,
			task.Repeat,
		)

		if err == nil {
			err = db.UpdateDate(next, id)
		}
	}

	if err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, struct{}{})
}
