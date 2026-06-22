package api

import (
	"net/http"

	"todo/pkg/db"
)

type TasksResp struct {
	Tasks []db.Task `json:"tasks"`
}

// tasksHandler обрабатывает GET /api/tasks.
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")
	tasks, err := db.GetTasks(search)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if tasks == nil {
		tasks = []db.Task{}
	}
	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
