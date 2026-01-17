package db

import (
	"fmt"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment,omitempty"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat)
	 VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("cant insert task: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("cant insert task: %w", err)
	}
	return id, nil
}

func Tasks(limit int, date, word string) ([]*Task, error) {
	var tasks []*Task
	var query string
	var forQuery []any

	if date != "" {
		query = `SELECT id, date, title, comment, repeat FROM scheduler
				WHERE date = ?
				LIMIT ?`
		forQuery = append(forQuery, date, limit)
	}
	if word != "" {
		wordFor := "%" + word + "%"
		query = `SELECT * FROM scheduler
				WHERE title LIKE ? OR comment LIKE ?
				ORDER BY date ASC
				LIMIT ?`
		forQuery = append(forQuery, wordFor, wordFor, limit)
	} else {
		query = `SELECT * FROM scheduler
				ORDER BY date ASC
				LIMIT ?`
		forQuery = append(forQuery, limit)
	}

	rows, err := db.Query(query, forQuery...)
	if err != nil {
		return nil, fmt.Errorf("error with query: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var task Task

		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("error with scan: %w", err)
		}
		tasks = append(tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row error: %w", err)
	}
	if tasks == nil {
		tasks = make([]*Task, 0)
	}
	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	var task Task

	query := `SELECT * FROM scheduler
				WHERE id = ?`
	err := db.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, fmt.Errorf("cant scan: %w", err)
	}
	return &task, nil
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return fmt.Errorf("ccant do query: %w", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cant return count of id: %w", err)
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

func DeleteTask(id string) error {
	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("cant do query: %w", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cant return count of id: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("not deleted: %w", err)
	}
	return nil
}

func UpdateDate(id string, date string) error {
	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := db.Exec(query, date, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cant return count of id: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("not updated: %w", err)
	}
	return nil
}
