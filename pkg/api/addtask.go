package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/radayka/go_final_project/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	if err := validateTask(&task); err != nil {
		writeError(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeDBError(w, err)
		return
	}

	writeJSON(w, map[string]string{
		"id": strconv.FormatInt(id, 10),
	}, http.StatusOK)
}

func validateTask(task *db.Task) error {
	if strings.TrimSpace(task.Title) == "" {
		return fmt.Errorf("не указан заголовок задачи")
	}

	return checkDate(task)
}

func checkDate(task *db.Task) error {
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	date, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("некорректный формат даты")
	}

	var next string

	if task.Repeat != "" {
		if len([]rune(task.Repeat)) > 128 {
			return fmt.Errorf("правило повторения слишком длинное")
		}

		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректное правило повторения: %w", err)
		}
	}

	if afterNow(now, date) {
		if task.Repeat == "" {
			task.Date = now.Format(DateFormat)
		} else {
			task.Date = next
		}
	}

	return nil
}
