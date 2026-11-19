package dbservice

import "testing"

func TestNewTask_EmptyName(t *testing.T) {
	task, err := NewTask("", "desc")
	if err == nil {
		t.Errorf("expected error, got nil")
	}
	if task != nil {
		t.Errorf("expected nil, got %v", task)
	}
}

func TestNewTask_EmptyDescription(t *testing.T) {
	task, err := NewTask("name", "")
	if err == nil {
		t.Errorf("expected error, got nil")
	}
	if task != nil {
		t.Errorf("expected nil, got %v", task)
	}
}

func TestNewTask_Empty(t *testing.T) {
	task, err := NewTask("", "")
	if err == nil {
		t.Errorf("expected error, got nil")
	}
	if task != nil {
		t.Errorf("expected nil, got %v", task)
	}
}

func TestNewTask_Success(t *testing.T) {
	task, err := NewTask("name", "desc")
	if err != nil {
		t.Fatalf("got error: ")
	}
	if task == nil {
		t.Fatalf("expected task, got nil")
	}
	if task.Completed != false {
		t.Fatalf("expected false, got true")
	}
	if task.CreatedAt.IsZero() {
		t.Fatalf("expected correct time, got any: %v", task.CreatedAt)
	}
	if task.Name != "name" {
		t.Errorf("expected name, got: %s", task.Name)
	}
	if task.Description != "desc" {
		t.Errorf("expected desc, got: %s", task.Description)
	}
	if task.CompletedAt != nil {
		t.Errorf("expected nil, got: %v", task.CompletedAt)
	}
}
