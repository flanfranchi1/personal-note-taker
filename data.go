package main

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

type Data struct {
	db *sql.DB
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
		completed_at DATETIME,
		deleted_at DATETIME
	);`
	_, err = db.Exec(statement)
	if err != nil {
		return nil, err
	}
	return &Data{db: db}, nil
}

func (d *Data) FindAll() ([]*Task, error) {
	rows, err := d.db.Query("SELECT id, content, state, source, created_at, updated_at, completed_at, deleted_at FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	taskList := make([]*Task, 0)

	for rows.Next() {
		t, err := d.fromDataToTask(rows)
		if err != nil {
			return nil, err
		}
		taskList = append(taskList, t)
	}
	return taskList, nil
}

func (d *Data) FindByID(id string) (*Task, error) {
	row, err := d.db.Query("SELECT id, content, state, source, created_at, updated_at, completed_at, deleted_at FROM tasks WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	defer row.Close()
	if row.Next() {
		return d.fromDataToTask(row)
	}
	return nil, nil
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

func (d *Data) Update(id string, payload UpdateTaskPayload) (*Task, error) {
	statement := `UPDATE tasks SET content = COALESCE(?, content), state = COALESCE(?, state), source = COALESCE(?, source), updated_at = ?, deleted_at = COALESCE(?, deleted_at), completed_at = COALESCE(?, completed_at) WHERE id = ?;`
	_, err := d.db.Exec(statement, payload.Content, payload.State, payload.Source, time.Now(), payload.DeletedAt, payload.CompletedAt, id)
	if err != nil {
		return nil, err
	}
	return d.FindByID(id)
}

func (d *Data) Delete(id string) (*Task, error) {
	removedAt := time.Now()
	doneState := "done"
	t, err := d.Update(id, UpdateTaskPayload{
		DeletedAt: &removedAt,
		State:     &doneState,
	})
	if err != nil {
		return t, err
	}
	if t == nil {
		return nil, fmt.Errorf("registro não encontrado para deleção")
	}
	return t, nil
}

func (d *Data) fromDataToTask(row *sql.Rows) (*Task, error) {
	var source sql.NullString
	var updatedAt sql.NullTime
	var completedAt sql.NullTime
	var deletedAt sql.NullTime

	t := new(Task)
	if err := row.Scan(&t.ID, &t.Content, &t.State, &source, &t.CreatedAt, &updatedAt, &completedAt, &deletedAt); err != nil {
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

	if deletedAt.Valid {
		t.DeletedAt = &deletedAt.Time
	}
	return t, nil
}
