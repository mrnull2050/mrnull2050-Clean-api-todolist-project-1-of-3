package models

import (
	"context"
	"database/sql"
	"time"
)

type TaskModel struct {
	DB *sql.DB
}

type Task struct {
	ID          int    `json:"id"  binding:"required"`
	OwnerID     int    `json:"ownerid" binding:"required"`
	Title       string `json:"title" binding:"required , min=3"`
	Description string `json:"description" binding:"min=3 , max=50"`
	Complate    bool   `json:"complated"`
}

func (tm *TaskModel) Create(task *Task) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `INSERT INTO tasks (ownerid , title , description , complated) VALUES($1,$2,$3,$4) RETUERNING id `

	return tm.DB.QueryRowContext(ctx, query, task.OwnerID, task.Title, task.Description, task.Complate).Scan(&task.ID)

}

func (tm *TaskModel) ListTasks() ([]*Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT * FROM tasks`

	row, err := tm.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	tasks := []*Task{}
	for row.Next() {
		var task Task
		err := row.Scan(&task.ID, &task.OwnerID, &task.Title, &task.Description, &task.Complate)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, nil
			}
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	return tasks, nil
}

func (tm *TaskModel) GetTaskById(id int) (*Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT * FROM tasks WHERE id = $1`
	var task Task
	err := tm.DB.QueryRowContext(ctx, query, id).Scan(&task.ID, &task.OwnerID, &task.Title, &task.Description, &task.Complate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &task, nil
}
func (tm *TaskModel) UpdateTask(task *Task) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `UPDATE tasks SET title = $1 , description = $2 , complated = $3 WHERE id = $4 `
	_, err := tm.DB.ExecContext(ctx, query, task.Title, task.Description, task.Complate, task.ID)
	if err != nil {
		return err
	}
	return nil
}
func (tm *TaskModel) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `DELETE FROM tasks  WHERE id = $1`

	_, err := tm.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	return nil

}
