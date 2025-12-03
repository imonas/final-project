package api

import (
	"fmt"
	"go1f/pkg/db"
	"net/http"
)

type TasksResp struct {
	Tasks []map[string]string `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("db error: %v", err)})
		return
	}

	out := make([]map[string]string, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, map[string]string{
			"id":      fmt.Sprintf("%d", t.ID),
			"date":    t.Date,
			"title":   t.Title,
			"comment": t.Comment,
			"repeat":  t.Repeat,
		})
	}
	if out == nil {
		out = []map[string]string{}
	}

	writeJSON(w, http.StatusOK, TasksResp{Tasks: out})
}
