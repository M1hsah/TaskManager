package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"taskmanager/internal/models"
)

type getTaskResponse struct {
	Task models.Task `json:"task"`
}

type getTasksResponse struct {
	Tasks []models.Task `json:"tasks"`
}

type createTaskRequest struct {
	Title string `json:"title"`
}

type updateTaskRequest struct {
	Title  *string `json:"title"`
	Status *string `json:"status"`
}

func (app *application) getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	parsedId, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error: Invalid Syntax", http.StatusBadRequest)
		return
	}
	task, err := app.tasks.Get(parsedId)
	if errors.Is(err, models.ErrNoRecord) {
		http.Error(w, "Error: Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Error: Failed to fetch task", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	response := getTaskResponse{Task: task}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (app *application) getTasksHandler(w http.ResponseWriter, r *http.Request) {
	projectId := r.PathValue("projectId")
	parsedId, err := strconv.Atoi(projectId)
	if err != nil {
		http.Error(w, "Error: Invalid Syntax", http.StatusBadRequest)
		return
	}
	_, err = app.projects.Get(parsedId)
	if errors.Is(err, models.ErrNoRecord) {
		http.Error(w, "Error: Project Not Found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Error: Failed to fetch project", http.StatusInternalServerError)
		return
	}
	tasks, err := app.tasks.GetTasksByProject(parsedId)
	if err != nil {
		http.Error(w, "Error: Failed to fetch tasks for project "+projectId, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	response := getTasksResponse{Tasks: tasks}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (app *application) createTaskHandler(w http.ResponseWriter, r *http.Request) {
	var input createTaskRequest
	projectId := r.PathValue("projectId")
	parsedId, err := strconv.Atoi(projectId)
	if err != nil {
		http.Error(w, "Error: Invalid Syntax", http.StatusBadRequest)
		return
	}
	_, err = app.projects.Get(parsedId)
	if errors.Is(err, models.ErrNoRecord) {
		http.Error(w, "Error: Project Not Found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Error: Failed to fetch project", http.StatusInternalServerError)
		return
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Error: Invalid request body", http.StatusBadRequest)
		return
	}

	if input.Title == "" {
		http.Error(w, "Error: Title is required", http.StatusBadRequest)
		return
	}

	task, err := app.tasks.Insert(input.Title, parsedId)
	if err != nil {
		http.Error(w, "Error: Failed to create task", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func (app *application) updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var input updateTaskRequest
	id := r.PathValue("id")
	parsedId, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error: Invalid Syntax", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Error: Invalid request body", http.StatusBadRequest)
		return
	}
	if input.Title == nil && input.Status == nil {
		http.Error(w, "Error: Request body cannot be empty", http.StatusBadRequest)
		return
	}
	if input.Title != nil && *input.Title == "" {
		http.Error(w, "Error: Title is required", http.StatusBadRequest)
		return
	}

	task, err := app.tasks.Update(input.Title, input.Status, parsedId)
	if errors.Is(err, models.ErrNoRecord) {
		http.Error(w, "Error: Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Error: Failed to Update task", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func (app *application) deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	parsedId, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error: Invalid Syntax", http.StatusBadRequest)
		return
	}
	err = app.tasks.Delete(parsedId)
	if errors.Is(err, models.ErrNoRecord) {
		http.Error(w, "Error: Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Error: Failed to delete task", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
