package api

import (
	"net/http"

	"github.com/radayka/go_final_project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if err := validateID(id); err != nil {
		writeError(w, err.Error())
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, struct{}{})
}
