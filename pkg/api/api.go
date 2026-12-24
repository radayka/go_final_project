package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/radayka/go_final_project/pkg/db"
)

func Init(mux *http.ServeMux) {
	mux.HandleFunc("/api/nextdate", nextDayHandler)
	mux.HandleFunc("/api/signin", signInHandler)

	mux.HandleFunc("/api/task", auth(taskHandler))
	mux.HandleFunc("/api/tasks", auth(tasksHandler))
	mux.HandleFunc("/api/task/done", auth(doneTaskHandler))
}

func writeJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=UTF-8",
	)

	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON encoding error: %v", err)
	}
}

func writeError(w http.ResponseWriter, message string, status int) {
	writeJSON(w, map[string]string{
		"error": message,
	}, status)
}

func writeInternalError(w http.ResponseWriter, err error) {
	log.Printf("Internal server error: %v", err)

	writeError(
		w,
		"Внутренняя ошибка",
		http.StatusInternalServerError,
	)
}

func writeDBError(w http.ResponseWriter, err error) {
	if errors.Is(err, db.ErrTaskNotFound) {
		writeError(
			w,
			"Задача не найдена",
			http.StatusNotFound,
		)
		return
	}

	writeInternalError(w, err)
}
