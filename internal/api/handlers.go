package api

import (
	"ToDo/internal/events"
	"ToDo/internal/pb"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MessageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

type Handler struct {
	lg       *slog.Logger
	producer MessageWriter
	tasks    pb.TaskServiceClient
}

func NewHandler(lg *slog.Logger, producer MessageWriter, tasks pb.TaskServiceClient) *Handler {
	return &Handler{
		lg:       lg,
		producer: producer,
		tasks:    tasks,
	}
}

func toTaskDTO(t *pb.Task) *TaskDTO {
	task := &TaskDTO{
		ID:          int(t.GetId()),
		Name:        t.GetName(),
		Description: t.GetDescription(),
		Completed:   t.GetCompleted(),
		CreatedAt:   t.GetCreatedAt().AsTime(),
	}

	if t.GetCompletedAt() != nil {
		taskCompletedAt := t.GetCompletedAt().AsTime()
		task.CompletedAt = &taskCompletedAt
	}

	return task
}

func (h *Handler) sendEvent(ctx context.Context, action string) {
	event := events.Event{
		Timestamp: time.Now(),
		Action:    action,
	}

	eventBy, err := json.Marshal(event)
	if err != nil {
		h.lg.Error("failed conv to bytes", "err", err)
		return
	}

	if err := h.producer.WriteMessages(ctx, kafka.Message{Value: eventBy}); err != nil {
		h.lg.Error("failed write message in kafka", "err", err)
	}
}

func (h *Handler) grpcStatusToHTTP(statusCodes codes.Code) int {
	switch statusCodes {
	case codes.NotFound:
		return http.StatusNotFound
	case codes.InvalidArgument:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}

}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	resp, err := h.tasks.ListTasks(r.Context(), &pb.ListTasksRequest{})
	if err != nil {
		w.WriteHeader(h.grpcStatusToHTTP(status.Code(err)))
		h.lg.Error("failed get resp", "err", err)
		return
	}

	tasks := make([]*TaskDTO, 0, len(resp.Tasks))

	for _, t := range resp.Tasks {
		tasks = append(tasks, toTaskDTO(t))
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		h.lg.Error("failed encode tasks", "err", err)
	}

	h.sendEvent(r.Context(), events.ActionList)

}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("empty query id")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("failed convert id", "err", err)
		return
	}

	_, err = h.tasks.DeleteTask(r.Context(), &pb.DeleteTaskRequest{Id: int64(id)})
	if err != nil {
		h.lg.Error("failed delete task", "err", err)
		w.WriteHeader(h.grpcStatusToHTTP(status.Code(err)))
		return
	}

	h.sendEvent(r.Context(), events.ActionDelete)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DoneTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("empty query id")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("failed convert id", "err", err)
		return
	}

	_, err = h.tasks.DoneTask(r.Context(), &pb.DoneTaskRequest{Id: int64(id)})
	if err != nil {
		h.lg.Error("failed done task", "err", err)
		w.WriteHeader(h.grpcStatusToHTTP(status.Code(err)))
		return
	}

	h.sendEvent(r.Context(), events.ActionDone)
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var task CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("failed decode request", "err", err)
		return
	}

	_, err := NewTask(task.Name, task.Description)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("failed validate task", "err", err)
		return
	}

	_, err = h.tasks.CreateTask(r.Context(), &pb.CreateTaskRequest{Name: task.Name, Description: task.Description})
	if err != nil {
		h.lg.Error("failed create task", "err", err)
		w.WriteHeader(h.grpcStatusToHTTP(status.Code(err)))
		return
	}

	h.sendEvent(r.Context(), events.ActionCreate)
	w.WriteHeader(http.StatusCreated)
}
