package dbservice

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	pool *pgxpool.Pool
	lg   *slog.Logger
}

func NewHandler(pool *pgxpool.Pool, lg *slog.Logger) *Handler {
	return &Handler{
		pool: pool,
		lg:   lg,
	}
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := ListTasks(r.Context(), h.pool)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("err list tasks", "err", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		h.lg.Error("encode tasks", "err", err)
	}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var task CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed decode request", "err", err)
		return
	}

	newTask, err := NewTask(task.Name, task.Description)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("failed validate task", "err", err)
		return
	}

	if err := CreateTask(r.Context(), h.pool, newTask.Name, newTask.Description, newTask.Completed, newTask.CreatedAt); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("err create task", "err", err)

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
		h.lg.Info("err convert id", "err", err)
		return
	}

	if err := DeleteTask(r.Context(), h.pool, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			w.WriteHeader(http.StatusNotFound)
			h.lg.Info("task not found", "err", err, "id", id)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed delete task", "err", err, "id", id)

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
		h.lg.Info("err convert id", "err", err)
		return
	}

	if err := DoneTask(r.Context(), h.pool, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			w.WriteHeader(http.StatusNotFound)
			h.lg.Info("task not found", "err", err, "id", id)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed update task", "err", err, "id", id)
		return
	}

}
