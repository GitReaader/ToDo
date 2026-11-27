package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/segmentio/kafka-go"
)

type fakeWriter struct{}

func (fakeWriter) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	return nil
}

func TestListTasks_Seccess(t *testing.T) {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"ID":1,"Name":"молоко","Description":"купить"}]`))
	}))

	defer fake.Close()

	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := NewHandler(fake.URL, lg, fake.Client(), fakeWriter{})

	req := httptest.NewRequest(http.MethodGet, "/list", nil)
	rec := httptest.NewRecorder()
	h.ListTasks(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

}

func TestListTasks_DBServiceError(t *testing.T) {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	defer fake.Close()

	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := NewHandler(fake.URL, lg, fake.Client(), fakeWriter{})

	req := httptest.NewRequest(http.MethodGet, "/list", nil)
	rec := httptest.NewRecorder()
	h.ListTasks(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

}

func TestCreateTask_BadJSON(t *testing.T) {

	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := NewHandler("", lg, &http.Client{}, fakeWriter{})

	req := httptest.NewRequest(http.MethodPost, "/create", strings.NewReader(`{"name":`))
	rec := httptest.NewRecorder()
	h.CreateTask(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

}
