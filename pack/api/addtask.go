package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sleepy-3/final-proj/pack/db"
)

func writeJson(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	js, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "cant conv to json", http.StatusInternalServerError)
	}

	_, err = w.Write(js)
	if err != nil {
		http.Error(w, "error with writing response", http.StatusInternalServerError)
	}
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer

	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		writeJson(w, map[string]string{"error": "cant to readed response"}, http.StatusBadRequest)
		return
	}
	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		writeJson(w, map[string]string{"error": "cant to conv from json"}, http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeJson(w, map[string]string{"error": "title is empty"}, http.StatusBadRequest)
		return
	}
	if err := checkDate(&task); err != nil {
		writeJson(w, map[string]string{"error": "error with datecheck"}, http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "cant to add a task in db"}, http.StatusBadRequest)
		return
	}

	writeJson(w, map[string]any{"id": id}, http.StatusOK)
}

func checkDate(task *db.Task) error {
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
		return nil
	}
	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("cant parse date for check: %w", err)
	}
	if now.After(t) && now.Format(dateFormat) != task.Date {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(dateFormat)
			return nil
		}
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("cant calculate: %w", err)
		}
		task.Date = next
	}
	return nil
}
