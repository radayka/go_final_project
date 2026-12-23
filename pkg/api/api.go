package api

import (
	"encoding/json"
	"log"
	"net/http"
)

func Init(mux *http.ServeMux) {
	mux.HandleFunc("/api/nextdate", nextDayHandler)
	mux.HandleFunc("/api/signin", signInHandler)

	mux.HandleFunc("/api/task", auth(taskHandler))
	mux.HandleFunc("/api/tasks", auth(tasksHandler))
	mux.HandleFunc("/api/task/done", auth(doneTaskHandler))
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=UTF-8",
	)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON encoding error: %v", err)
	}
}

func writeError(w http.ResponseWriter, message string) {
	writeJSON(w, map[string]string{
		"error": message,
	})
}
