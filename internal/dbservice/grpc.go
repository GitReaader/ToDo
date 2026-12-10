package dbservice

import (
	"ToDo/internal/pb"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPCServer struct {
	pb.UnimplementedTaskServiceServer
	pool  *pgxpool.Pool
	lg    *slog.Logger
	cache *redis.Client
}

func NewGRPCServer(pool *pgxpool.Pool, lg *slog.Logger, cache *redis.Client) *GRPCServer {
	return &GRPCServer{
		pool:  pool,
		lg:    lg,
		cache: cache,
	}
}

func toPBTask(t *Task) *pb.Task {
	task := &pb.Task{Id: int64(t.ID),
		Name:        t.Name,
		Description: t.Description,
		Completed:   t.Completed,
		CreatedAt:   timestamppb.New(t.CreatedAt),
	}

	if t.CompletedAt != nil {
		task.CompletedAt = timestamppb.New(*t.CompletedAt)
	}

	return task
}

func (grpcsrv *GRPCServer) DeleteTask(ctx context.Context, req *pb.DeleteTaskRequest) (*pb.DeleteTaskResponse, error) {
	id := req.GetId()

	if err := DeleteTask(ctx, grpcsrv.pool, int(id)); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			grpcsrv.lg.Info("task not found", "err", err, "id", id)
			return nil, status.Error(codes.NotFound, "not found")
		}
		grpcsrv.lg.Error("failed delete task", "err", err, "id", id)
		return nil, status.Error(codes.Internal, "failed delete task")
	}

	if err := grpcsrv.cache.Del(ctx, cacheKeyList).Err(); err != nil {
		grpcsrv.lg.Warn("failed delete tasks", "id", id, "err", err)
	}

	return &pb.DeleteTaskResponse{}, nil
}

func (grpcsrv *GRPCServer) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskResponse, error) {
	name := req.GetName()
	description := req.GetDescription()

	newTask, err := NewTask(name, description)
	if err != nil {
		grpcsrv.lg.Info("failed validate task", "err", err)
		return nil, status.Error(codes.InvalidArgument, "bad data")
	}

	if err := CreateTask(ctx,
		grpcsrv.pool,
		newTask.Name,
		newTask.Description,
		newTask.Completed,
		newTask.CreatedAt); err != nil {

		grpcsrv.lg.Error("err create task", "err", err)
		return nil, status.Error(codes.Internal, "failed create task")
	}

	if err := grpcsrv.cache.Del(ctx, cacheKeyList).Err(); err != nil {
		grpcsrv.lg.Warn("failed clear cache", "err", err)
	}

	return &pb.CreateTaskResponse{}, nil
}

func (grpcsrv *GRPCServer) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksResponse, error) {
	var data []*Task

	res, err := grpcsrv.cache.Get(ctx, cacheKeyList).Result()

	if err == nil {
		if err := json.Unmarshal([]byte(res), &data); err != nil {
			grpcsrv.lg.Error("failed convert bytes", "err", err)
			if err := grpcsrv.cache.Del(ctx, cacheKeyList).Err(); err != nil {
				grpcsrv.lg.Warn("error clear cache", "err", err)
			}
		} else {

			result := make([]*pb.Task, 0, len(data))

			for _, t := range data {
				result = append(result, toPBTask(t))
			}

			return &pb.ListTasksResponse{Tasks: result}, nil
		}
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		grpcsrv.lg.Warn("redis is not work", "err", err)
	}

	data, err = ListTasks(ctx, grpcsrv.pool)
	if err != nil {
		grpcsrv.lg.Error("err list tasks", "err", err)
		return nil, status.Error(codes.Internal, "err list tasks")
	}

	readyData, err := json.Marshal(data)
	if err != nil {
		grpcsrv.lg.Warn("failed convert tasks in byte", "err", err)
	} else {
		if err := grpcsrv.cache.Set(ctx, cacheKeyList, readyData, 10*time.Minute).Err(); err != nil {
			grpcsrv.lg.Warn("fail save in redis", "err", err)
		}
	}

	result := make([]*pb.Task, 0, len(data))

	for _, t := range data {
		result = append(result, toPBTask(t))
	}

	return &pb.ListTasksResponse{Tasks: result}, nil
}

func (grpcsrv *GRPCServer) DoneTask(ctx context.Context, req *pb.DoneTaskRequest) (*pb.DoneTaskResponse, error) {
	id := req.GetId()

	if err := DoneTask(ctx, grpcsrv.pool, int(id)); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			grpcsrv.lg.Info("task not found", "err", err, "id", id)
			return nil, status.Error(codes.NotFound, "not found")
		}
		grpcsrv.lg.Error("failed update task", "err", err, "id", id)
		return nil, status.Error(codes.Internal, "failed done task")
	}

	if err := grpcsrv.cache.Del(ctx, cacheKeyList).Err(); err != nil {
		grpcsrv.lg.Warn("failed clear cache", "id", id, "err", err)
	}

	return &pb.DoneTaskResponse{}, nil
}
