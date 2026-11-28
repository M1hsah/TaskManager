package models

import (
	"database/sql"
	"errors"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	ProjectID int       `json:"projectId"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type TaskModel struct {
	DB *sql.DB
}

func (m *TaskModel) Get(id int) (Task, error) {
	var t Task
	err := m.DB.QueryRow("SELECT id, project_id, title, status, created_at FROM tasks WHERE id = $1", id).Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrNoRecord
	}
	if err != nil {
		return Task{}, err
	}

	return t, nil
}

func (m *TaskModel) Update(title, status *string, id int) (Task, error) {
	var t Task
	task, err := m.Get(id)
	if err != nil {
		return Task{}, err
	}
	updatedTitle := task.Title
	updatedStatus := task.Status
	if title != nil {
		updatedTitle = *title
	}
	if status != nil {
		updatedStatus = *status
	}

	err = m.DB.QueryRow("UPDATE tasks SET title = $1, status = $2 WHERE id = $3 RETURNING id, project_id, title, status, created_at", updatedTitle, updatedStatus, id).Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrNoRecord
	}
	if err != nil {
		return Task{}, err
	}

	return t, nil
}

func (m *TaskModel) GetTasksByProject(projectId int) ([]Task, error) {
	rows, err := m.DB.Query("SELECT id, project_id, title, status, created_at FROM tasks WHERE project_id = $1", projectId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (m *TaskModel) Insert(title string, projectId int) (Task, error) {
	var t Task
	row := m.DB.QueryRow(
		"INSERT INTO tasks (project_id, title) VALUES ($1, $2) RETURNING id, project_id, title, status, created_at",
		projectId,
		title,
	)
	err := row.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Status, &t.CreatedAt)
	if err != nil {
		return Task{}, err
	}
	return t, nil
}

func (m *TaskModel) Delete(id int) error {
	res, err := m.DB.Exec("DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNoRecord
	}
	return nil
}
