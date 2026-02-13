package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/sleepy-3/final-proj/pack/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := db.GetTask(r.FormValue("id"))
	if err != nil {
		writeJson(w, map[string]any{"error": "wrong id"}, http.StatusBadRequest)
		return
	}
	writeJson(w, task, http.StatusOK)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer

	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		writeJson(w, map[string]any{"error": "cant to take param from url"}, http.StatusBadRequest)
		return
	}
	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		writeJson(w, map[string]any{"error": "cant to conv from json"}, http.StatusBadRequest)
		return
	}
	if task.ID == "" {
		writeJson(w, map[string]any{"error": "id is empty"}, http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeJson(w, map[string]any{"error": "title is empty"}, http.StatusBadRequest)
		return
	}
	if err := checkDate(&task); err != nil {
		writeJson(w, map[string]any{"error": "title is empty"}, http.StatusBadRequest)
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, map[string]any{"error": "cant to update task"}, http.StatusBadRequest)
		return
	}

	writeJson(w, map[string]any{}, http.StatusOK)
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	if id == "" {
		writeJson(w, map[string]string{"error": "id is empty"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]any{"error": "cant to select task"}, http.StatusBadRequest)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJson(w, map[string]any{"error": "cant to delete task"}, http.StatusBadRequest)
			return
		}
	} else {
		newDate, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeJson(w, map[string]any{"error": "cant to calculate task"}, http.StatusBadRequest)
			return
		}

		db.UpdateDate(id, newDate)
	}

	writeJson(w, map[string]any{}, http.StatusOK)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	if id == "" {
		writeJson(w, map[string]string{"error": "id is empty"}, http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJson(w, map[string]any{"error": "cant to delete task"}, http.StatusBadRequest)
		return
	}

	writeJson(w, map[string]any{}, http.StatusOK)
}
