package dbservice

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTask(ctx context.Context, pool *pgxpool.Pool, name string, description string, completed bool, createdAt time.Time) error {

	sqlQuery := `
	INSERT INTO	tasks(name, description, completed, created_at)
	VALUES($1, $2, $3, $4);
	`

	_, err := pool.Exec(ctx, sqlQuery, name, description, completed, createdAt)
	if err != nil {
		return fmt.Errorf("failed create task: %w", err)
	}

	return nil
}

func ListTasks(ctx context.Context, pool *pgxpool.Pool) ([]*Task, error) {

	sqlQuery := `
	SELECT id, name, description, completed, created_at, completed_at 
	FROM tasks
	ORDER BY id
	`
	rows, err := pool.Query(ctx, sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("failed list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]*Task, 0)
	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.Completed, &t.CreatedAt, &t.CompletedAt)
		if err != nil {
			return nil, fmt.Errorf("failed scan rows in table: %w", err)
		}

		tasks = append(tasks, &t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterate rows: %w", err)
	}

	return tasks, nil
}

var ErrTaskNotFound = errors.New("task not found")

func DeleteTask(ctx context.Context, pool *pgxpool.Pool, id int) error {

	sqlQuery := `
	DELETE FROM tasks
	WHERE id = $1;
	`

	tag, err := pool.Exec(ctx, sqlQuery, id)
	if err != nil {
		return fmt.Errorf("failed delete task: %w", err)
	}

	deleted := tag.RowsAffected()
	if deleted == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func DoneTask(ctx context.Context, pool *pgxpool.Pool, id int) error {

	sqlQuery := `
	UPDATE tasks
	SET completed = TRUE, completed_at = $1
	WHERE id = $2
	`
	tag, err := pool.Exec(ctx, sqlQuery, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed update task: %w", err)
	}

	updated := tag.RowsAffected()
	if updated == 0 {
		return ErrTaskNotFound
	}

	return nil
}
