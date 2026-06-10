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
	DeletedAt   *time.Time `json:"deleted_at"`
}

type TaskRepository interface {
	FindAll() ([]*Task, error)
	FindByID(string) (*Task, error)
	Create(*Task) (*Task, error)
	Remove(string) error
	Update(string, *Task) (*Task, error)
	Delete(string) error
}

type UpdateTaskPayload struct {
	Content     *string    `json:"content,omitempty"`
	State       *string    `json:"state,omitempty"`
	Source      *string    `json:"source,omitempty"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func NewTask(content string, source *string) *Task {
	return &Task{
		Content:   content,
		State:     "Inbox",
		Source:    source,
		CreatedAt: time.Now(),
	}
}
