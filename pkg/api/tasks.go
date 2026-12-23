package api

import (
	"net/http"
	"strings"

	"github.com/radayka/go_final_project/pkg/db"
)

const tasksLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	search := strings.TrimSpace(r.URL.Query().Get("search"))

	var tasks []*db.Task
	var err error

	if search == "" {
		tasks, err = db.Tasks(tasksLimit)
	} else {
		tasks, err = db.SearchTasks(tasksLimit, search)
	}

	if err != nil {
		writeError(w, "Ошибка получения задач: "+err.Error())
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
