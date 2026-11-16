package dbservice

import (
	"errors"
	"time"
)

type Task struct {
	ID          int
	Name        string
	Description string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

func NewTask(name string, description string) (*Task, error) {
	if name == "" {
		return nil, errors.New("Empty name")
	}
	if description == "" {
		return nil, errors.New("Empty description")
	}

	return &Task{
		Name:        name,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}, nil
}
