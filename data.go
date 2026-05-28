package main

import (
	"database/sql"
	"strconv"

	_ "modernc.org/sqlite"
)

type Data struct {
	db sql.DB
}

func NewDatabase(dbPath string) (*Data, error) {
	dsn := dbPath + "?_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	statement := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT NOT NULL,
		state TEXT NOT NULL,
		source TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME,
		completed_at DATETIME
	);`
	_, err = db.Exec(statement)
	if err != nil {
		return nil, err
	}
	return &Data{db: *db}, nil
}

func (d *Data) FindAll() ([]*Task, error) {
	rows, err := d.db.Query("SELECT id, content, state, source, created_at, updated_at, completed_at FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var source sql.NullString
	var updatedAt sql.NullTime
	var completedAt sql.NullTime
	taskList := make([]*Task, 0)
	for rows.Next() {
		t := new(Task)
		if err := rows.Scan(&t.ID, &t.Content, &t.State, &source, &t.CreatedAt, &updatedAt, &completedAt); err != nil {
			return nil, err
		}
		if source.Valid {
			t.Source = &source.String
		}
		if updatedAt.Valid {
			t.UpdatedAt = &updatedAt.Time
		}
		if completedAt.Valid {
			t.CompletedAt = &completedAt.Time
		}
		taskList = append(taskList, t)
	}
	return taskList, nil
}

func (d *Data) Create(t *Task) (*Task, error) {
	statement := `INSERT INTO tasks (content, state, source, created_at) VALUES (?, ?, ?, ?);`
	result, err := d.db.Exec(statement, t.Content, t.State, t.Source, t.CreatedAt)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	t.ID = strconv.FormatInt(id, 10)
	return t, nil
}
