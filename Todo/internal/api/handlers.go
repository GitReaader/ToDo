package api

import (
	"ToDo/internal/events"
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/segmentio/kafka-go"
)

type MessageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

type Handler struct {
	url      string
	lg       *slog.Logger
	client   *http.Client
	producer MessageWriter
}

func NewHandler(url string, lg *slog.Logger, client *http.Client, producer MessageWriter) *Handler {
	return &Handler{
		url:      url,
		lg:       lg,
		client:   client,
		producer: producer,
	}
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

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	var tasks []*TaskDTO

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, h.url+"/tasks", nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("err make list req", "err", err)
		return
	}

	resp, err := h.client.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get info", "err", err)
		return
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		w.WriteHeader(resp.StatusCode)
		h.lg.Error("failed get resp", "status", resp.StatusCode)
		return
	}

	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed decode", "err", err)

		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		h.lg.Error("failed encode tasks", "err", err)
	}

	w.WriteHeader(resp.StatusCode)

	if resp.StatusCode == http.StatusOK {
		h.sendEvent(r.Context(), events.ActionList)
	}
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("empty query id")
		return
	}

	reqDel, err := http.NewRequestWithContext(r.Context(), http.MethodDelete, h.url+"/tasks?id="+url.QueryEscape(idStr), nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("err make del req", "err", err)
		return
	}

	resp, err := h.client.Do(reqDel)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get response", "err", err)
		return
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	w.WriteHeader(resp.StatusCode)

	if resp.StatusCode == http.StatusNoContent {
		h.sendEvent(r.Context(), events.ActionDelete)
	}
}

func (h *Handler) DoneTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		h.lg.Info("empty query id")
		return
	}

	reqDone, err := http.NewRequestWithContext(r.Context(), http.MethodPatch, h.url+"/tasks?id="+url.QueryEscape(idStr), nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("err make done req", "err", err)
		return
	}

	resp, err := h.client.Do(reqDone)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get response", "err", err)
		return
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	w.WriteHeader(resp.StatusCode)

	if resp.StatusCode == http.StatusOK {
		h.sendEvent(r.Context(), events.ActionDone)
	}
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

	taskBy, err := json.Marshal(task)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed conv to bytes", "err", err)
		return
	}

	taskReady := bytes.NewReader(taskBy)

	reqCreate, err := http.NewRequestWithContext(r.Context(), http.MethodPost, h.url+"/tasks", taskReady)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("err make create req", "err", err)

		return
	}

	reqCreate.Header.Set("Content-Type", "application/json")

	resp, err := h.client.Do(reqCreate)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get response", "err", err)
		return
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	w.WriteHeader(resp.StatusCode)

	if resp.StatusCode == http.StatusCreated {
		h.sendEvent(r.Context(), events.ActionCreate)
	}
}
