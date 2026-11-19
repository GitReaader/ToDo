package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
)

type Handler struct {
	url string
	lg  *slog.Logger
}

func NewHandler(url string, lg *slog.Logger) *Handler {
	return &Handler{
		url: url,
		lg:  lg,
	}
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	var tasks []*TaskDTO

	resp, err := http.Get(h.url + "/tasks")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get info", "err", err)
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		w.WriteHeader(resp.StatusCode)
		h.lg.Error("failed get resp", "err", err)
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

	resp, err := http.DefaultClient.Do(reqDel)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get response", "err", err)
		return
	}

	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)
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

	resp, err := http.DefaultClient.Do(reqDone)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get response", "err", err)
		return
	}

	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var task CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed decode request", "err", err)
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

	resp, err := http.DefaultClient.Do(reqCreate)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.lg.Error("failed get response", "err", err)
		return
	}
	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)

}
