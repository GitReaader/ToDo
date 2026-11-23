package dbservice

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	pool  *pgxpool.Pool
	lg    *slog.Logger
	cache *redis.Client
}

func NewHandler(pool *pgxpool.Pool, lg *slog.Logger, cache *redis.Client) *Handler {
	return &Handler{
		pool:  pool,
		lg:    lg,
		cache: cache,
	}
}

const cacheKeyList = "list"

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	res, err := h.cache.Get(r.Context(), cacheKeyList).Result()

	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(res)); err != nil {
			h.lg.Error("failed write response", "err", err)
		}
		return
	}
	if !errors.Is(err, redis.Nil) {
		h.lg.Warn("redis is not work", "err", err)
	}

	data, err := ListTasks(r.Context(), h.pool)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("err list tasks", "err", err)
		return
	}

	readyData, err := json.Marshal(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed convert tasks in byte", "err", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(readyData); err != nil {
		h.lg.Error("failed write response", "err", err)
	}

	if err := h.cache.Set(r.Context(), cacheKeyList, readyData, 10*time.Minute).Err(); err != nil {
		h.lg.Warn("fail save in redis", "err", err)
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

	if err := h.cache.Del(r.Context(), cacheKeyList).Err(); err != nil {
		h.lg.Warn("failed delete tasks", "err", err)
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

	if err := h.cache.Del(r.Context(), cacheKeyList).Err(); err != nil {
		h.lg.Warn("failed delete tasks", "id", id, "err", err)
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

	if err := h.cache.Del(r.Context(), cacheKeyList).Err(); err != nil {
		h.lg.Warn("failed delete tasks", "id", id, "err", err)
	}

}
