package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Server struct {
	storage *Data
}

func (s *Server) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var payload Task
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	log.Printf("Received task creation request: %+v", payload)
	response, err := s.storage.Create(NewTask(payload.Content, payload.Source))
	if err != nil {
		http.Error(w, "Failed to create task", http.StatusInternalServerError)
		return
	}
	log.Printf("Task created successfully: %+v", response)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (s *Server) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.storage.FindAll()
	if err != nil {
		http.Error(w, "Failed to retrieve tasks", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (s *Server) FindByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/tasks/"):]
	task, err := s.storage.FindByID(id)
	if err != nil {
		http.Error(w, "Failed to retrieve task", http.StatusInternalServerError)
		return
	}
	if task == nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func (s *Server) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/tasks/"):]
	var payload UpdateTaskPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if payload.State != nil && *payload.State == "done" {
		now := time.Now()
		payload.CompletedAt = &now
	}
	log.Printf("Received task update request for ID %s: %+v", id, payload)
	response, err := s.storage.Update(id, payload)
	if err != nil {
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}
	if response == nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/tasks/"):]
	response, err := s.storage.Delete(id)
	if err != nil {
		http.Error(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	db, err := NewDatabase("/data/tasks.db")
	if err != nil {
		log.Fatal(err)
	}
	server := &Server{storage: db}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", server.CreateTaskHandler)
	mux.HandleFunc("GET /tasks", server.GetTasksHandler)
	mux.HandleFunc("GET /tasks/{id}", server.FindByIDHandler)
	mux.HandleFunc("PATCH /tasks/{id}", server.UpdateTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}", server.DeleteTaskHandler)
	if port := os.Getenv("PORT"); port != "" {
		log.Printf("Using port from environment variable: %s", port)
		http.ListenAndServe(":"+port, mux)
	} else {
		http.ListenAndServe(":8080", mux)
	}
}
