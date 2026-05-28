package main

import (
	"time"
)

type Task struct {
	ID          string     `json:"id"`
	Content     string     `json:"content"`
	State       string     `json:"state"`
	Source      *string    `json:"source"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type TaskRepository interface {
	FindAll() ([]*Task, error)
	FindByID(string) (*Task, error)
	Create(*Task) (*Task, error)
	Remove(string) error
	Update(*Task) (*Task, error)
	Delete(string) error
}

func NewTask(content string, source *string) *Task {
	return &Task{
		Content:   content,
		State:     "Inbox",
		Source:    source,
		CreatedAt: time.Now(),
	}
}
