package api

import (
	"log"
	"net/http"

	"final/pkg/db"
)

const limit = 50

func GetTasksHandler(w http.ResponseWriter, r *http.Request) {

	tasks, err := db.Tasks(limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("error receiving tasks ", err)
		writeJson(w, map[string]string{"error": "error receiving tasks"})
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	w.WriteHeader(http.StatusOK)
	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
