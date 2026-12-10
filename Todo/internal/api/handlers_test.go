package api

import (
	"ToDo/internal/pb"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeWriter struct{}

func (fakeWriter) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	return nil
}

type fakeTaskClient struct {
	listResp *pb.ListTasksResponse
	delErr   error
	listErr  error
}

func (f *fakeTaskClient) ListTasks(ctx context.Context, in *pb.ListTasksRequest, opts ...grpc.CallOption) (*pb.ListTasksResponse, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.listResp, nil
}

func (f *fakeTaskClient) CreateTask(ctx context.Context, in *pb.CreateTaskRequest, opts ...grpc.CallOption) (*pb.CreateTaskResponse, error) {
	return &pb.CreateTaskResponse{}, nil
}

func (f *fakeTaskClient) DoneTask(ctx context.Context, in *pb.DoneTaskRequest, opts ...grpc.CallOption) (*pb.DoneTaskResponse, error) {
	return &pb.DoneTaskResponse{}, nil
}

func (f *fakeTaskClient) DeleteTask(ctx context.Context, in *pb.DeleteTaskRequest, opts ...grpc.CallOption) (*pb.DeleteTaskResponse, error) {
	if f.delErr != nil {
		return nil, f.delErr
	}
	return &pb.DeleteTaskResponse{}, nil
}

func TestListTasks_Success(t *testing.T) {
	listResp := &pb.ListTasksResponse{
		Tasks: []*pb.Task{
			{Id: 1, Name: "milk", Description: "buy milk"},
		},
	}

	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := NewHandler(lg, fakeWriter{}, &fakeTaskClient{listResp: listResp})

	req := httptest.NewRequest(http.MethodGet, "/list", nil)
	rec := httptest.NewRecorder()
	h.ListTasks(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestListTasks_DBServiceError(t *testing.T) {
	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := NewHandler(lg, fakeWriter{}, &fakeTaskClient{listErr: errors.New("database error")})

	req := httptest.NewRequest(http.MethodGet, "/list", nil)
	rec := httptest.NewRecorder()
	h.ListTasks(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestDeleteTask_NotFound(t *testing.T) {
	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := NewHandler(lg, fakeWriter{}, &fakeTaskClient{delErr: status.Error(codes.NotFound, "task not found")})

	req := httptest.NewRequest(http.MethodDelete, "/delete?id=1", nil)
	rec := httptest.NewRecorder()
	h.DeleteTask(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestCreateTask_BadJSON(t *testing.T) {
	lg := slog.New(slog.NewTextHandler(io.Discard, nil))

	h := NewHandler(lg, fakeWriter{}, &fakeTaskClient{})

	req := httptest.NewRequest(http.MethodPost, "/create", strings.NewReader(`{"name":`))
	rec := httptest.NewRecorder()
	h.CreateTask(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
