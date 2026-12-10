package api

import (
	"errors"
	"time"
)

type TaskDTO struct {
	ID          int
	Name        string
	Description string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type CreateTaskRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func NewTask(name string, description string) (*TaskDTO, error) {
	if name == "" {
		return nil, errors.New("empty name")
	}
	if description == "" {
		return nil, errors.New("empty description")
	}

	return &TaskDTO{
		Name:        name,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}, nil
}
