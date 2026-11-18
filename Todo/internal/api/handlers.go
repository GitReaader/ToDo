package api

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
)

type Handler struct {
	url string
}

func NewHandler(url string) *Handler {
	return &Handler{url: url}
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	var tasks []*TaskDTO

	resp, err := http.Get(h.url + "/tasks")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed get info: %v", err)
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		w.WriteHeader(resp.StatusCode)
		log.Printf("failed get resp: %v", resp.StatusCode)
		return
	}

	if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed decode: %v", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		log.Printf("encode tasks: %v", err)
	}
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("empty query id")
		return
	}

	reqDel, err := http.NewRequestWithContext(r.Context(), http.MethodDelete, h.url+"/tasks?id="+url.QueryEscape(idStr), nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("err make del req: %v", err)
		return
	}

	resp, err := http.DefaultClient.Do(reqDel)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed get response: %v", err)
		return
	}

	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)
}

func (h *Handler) DoneTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("empty query id")
		return
	}

	reqDone, err := http.NewRequestWithContext(r.Context(), http.MethodPatch, h.url+"/tasks?id="+url.QueryEscape(idStr), nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("err make done req: %v", err)
		return
	}

	resp, err := http.DefaultClient.Do(reqDone)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed get response: %v", err)
		return
	}

	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var task CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("failed decode request: %v", err)
		return
	}

	_, err := NewTask(task.Name, task.Description)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("failed validate task: %v", err)
		return
	}

	taskBy, err := json.Marshal(task)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed conv to bytes: %v", err)
		return
	}

	taskReady := bytes.NewReader(taskBy)

	reqCreate, err := http.NewRequestWithContext(r.Context(), http.MethodPost, h.url+"/tasks", taskReady)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("err make create req: %v", err)
		return
	}

	reqCreate.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(reqCreate)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed get response: %v", err)
		return
	}
	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)

}
