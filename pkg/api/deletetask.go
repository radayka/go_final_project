package api

import (
	"net/http"

	"github.com/radayka/go_final_project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if err := validateID(id); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeDBError(w, err)
		return
	}

	writeJSON(w, struct{}{}, http.StatusOK)
}
