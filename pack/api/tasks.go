package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/sleepy-3/final-proj/pack/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	var tasks []*db.Task
	var err error

	if r.Method != http.MethodGet {
		writeJson(w, fmt.Errorf("wrong method: %w", err), http.StatusBadRequest)
		return
	}

	search := r.FormValue("search")

	if search == "" {
		tasks, err = db.Tasks(50, "", "")
		if err != nil {
			writeJson(w, fmt.Errorf("cant select tasks: %w", err), http.StatusBadRequest)
			return
		}
	}
	if dateParse, err := time.Parse("02.01.2006", search); err != nil {
		tasks, err = db.Tasks(50, "", search)
		if err != nil {
			writeJson(w, fmt.Errorf("cant select tasks with word: %w", err), http.StatusBadRequest)
			return
		}
	} else {
		tasks, err = db.Tasks(50, dateParse.Format(dateFormat), "")
		if err != nil {
			writeJson(w, fmt.Errorf("cant select tasks with date: %w", err), http.StatusBadRequest)
			return
		}
	}
	writeJson(w, TasksResp{
		Tasks: tasks,
	}, http.StatusOK)
}
