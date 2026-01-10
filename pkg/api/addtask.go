package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"final/pkg/db"
)

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		GetTaskHandlerId(w, r)
	case http.MethodPut:
		DeleteTaskHandler(w, r)
	case http.MethodGet:
		UpdateTaskHandler(w, r)
	case http.MethodDelete:
		AddTaskHandler(w, r)
	default:
		http.Error(w, "incorrect method", http.StatusMethodNotAllowed)
	}
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	idString := r.URL.Query().Get("id")
	if idString == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("id can't be empty")
		writeJson(w, map[string]string{"error": "id can't be empty"})
		return
	}

	err := db.DeleteTask(idString)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("task deletion error:", err)
		writeJson(w, map[string]string{"error": "task deletion error"})
		return
	}

	writeJson(w, map[string]any{})
}

func GetTaskHandlerId(w http.ResponseWriter, r *http.Request) {

	idString := r.URL.Query().Get("id")
	if idString == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("id can't be empty")
		writeJson(w, map[string]string{"error": "id can't be empty"})
		return
	}

	id, err := strconv.Atoi(idString)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("incorrect id:", err)
		writeJson(w, map[string]string{"error": "incorrect id"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		log.Println("task is not found:", err)
		writeJson(w, map[string]string{"error": "task is not found"})
		return
	}

	w.WriteHeader(http.StatusOK)
	writeJson(w, task)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("JSON deserializing error:", err)
		writeJson(w, map[string]string{"error": "JSON deserializing error"})
		return
	}

	if task.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("title can't be empty")
		writeJson(w, map[string]string{"error": "title can't be empty"})
		return
	}

	if task.ID == "0" {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("id can't be empty")
		writeJson(w, map[string]string{"error": "id can't be empty"})
		return
	}

	err = dataCheck(&task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("date verification error:", err)
		writeJson(w, map[string]string{"error": "date verification error"})
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("task update error:", err)
		writeJson(w, map[string]string{"error": "task update error"})
		return
	}

	writeJson(w, map[string]any{})
}

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("JSON deserializing error:", err)
		writeJson(w, map[string]string{"error": "JSON deserializing error"})
		return
	}

	if task.Title == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("title can't be empty")
		writeJson(w, map[string]string{"error": "title can't be empty"})
		return
	}

	err = dataCheck(&task)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("date verification error:", err)
		writeJson(w, map[string]string{"error": "date verification error"})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("error adding task:", err)
		writeJson(w, map[string]string{"error": "error adding task"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	writeJson(w, map[string]any{"id": id})
}

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "incorrect method", http.StatusMethodNotAllowed)
		return
	}

	idString := r.URL.Query().Get("id")
	if idString == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("id can't be empty")
		writeJson(w, map[string]string{"error": "id can't be empty"})
		return
	}

	idInt, err := strconv.Atoi(idString)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("incorrect format:", err)
		writeJson(w, map[string]string{"error": "incorrect format"})
		return

	}

	task, err := db.GetTask(idInt)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		log.Println("task is not found:", err)
		writeJson(w, map[string]string{"error": "task is not found"})
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(idString)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Println("task deletion error:", err)
			writeJson(w, map[string]string{"error": "task deletion error"})
		}
		writeJson(w, map[string]any{})
		return
	}

	nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("NextDate error", err)
		writeJson(w, map[string]string{"error": "NextDate error"})
		return
	}

	err = db.UpdateDate(nextDate, idString)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("date update error:", err)
		writeJson(w, map[string]string{"error": "date update error"})
		return
	}

	writeJson(w, map[string]any{})

}

func writeJson(w http.ResponseWriter, date any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(date); err != nil {
		log.Println("JSON encoding error:", err)
	}
}

func dataCheck(task *db.Task) error {
	now := time.Now().Truncate(24 * time.Hour)

	if task.Date == "" {
		task.Date = now.Format(formatDate)
	}

	t, err := time.Parse(formatDate, task.Date)
	if err != nil {
		log.Println("incorrect date format")
		return fmt.Errorf("date error: %w", err)
	}

	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			log.Println("incorrect repeat")
			return fmt.Errorf("repeat error: %w", err)
		}

		if !t.After(now) {
			task.Date = next
		} else {
			if t.Before(now.Truncate(24 * time.Hour)) {
				task.Date = now.Format(formatDate)
			}
			return nil
		}
	}

	if !t.After(now) {
		task.Date = now.Format(formatDate)
	}
	return nil
}
