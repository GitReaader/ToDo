package dbservice

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{
		pool: pool,
	}
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := ListTasks(r.Context(), h.pool)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("err list tasks: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		log.Printf("encode tasks: %v", err)
	}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var task CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("failed decode request: %v", err)
		return
	}

	newTask, err := NewTask(task.Name, task.Description)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("failed validate task: %v", err)
		return
	}

	if err := CreateTask(r.Context(), h.pool, newTask.Name, newTask.Description, newTask.Completed, newTask.CreatedAt); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("err create task: %v", err)
		return
	}

	w.WriteHeader(http.StatusCreated)

}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	idStr := q.Get("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("err convert id: %v", err)
		return
	}

	if err := DeleteTask(r.Context(), h.pool, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			w.WriteHeader(http.StatusNotFound)
			log.Printf("task not found: %v", err)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed delete task: %v", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DoneTask(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	idStr := q.Get("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("err convert id: %v", err)
		return
	}

	if err := DoneTask(r.Context(), h.pool, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			w.WriteHeader(http.StatusNotFound)
			log.Printf("task not found: %v", err)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed update task: %v", err)
		return
	}

}
