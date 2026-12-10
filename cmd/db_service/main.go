package main

import (
	"ToDo/internal/dbservice"
	"ToDo/internal/logger"
	"ToDo/internal/pb"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

func main() {
	sysCtx, sysCtxCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer sysCtxCancel()

	dbctx, dbctxCancel := context.WithCancel(context.Background())
	defer dbctxCancel()

	lg, file, err := logger.NewLogger("db")
	if err != nil {
		fmt.Println("logger load err:", err)
		return
	}

	defer func() {
		_ = file.Close()
	}()

	_ = godotenv.Load()
	if os.Getenv("DATABASE_URL") == "" {
		lg.Error("failed get env data, empty", "var", "DATABASE_URL")
		os.Exit(1)
	}

	if os.Getenv("REDIS_URL") == "" {
		lg.Error("failed get env data, empty", "var", "REDIS_URL")
		os.Exit(1)
	}

	pingCtx, pingCtxCancel := context.WithTimeout(dbctx, 10*time.Second)
	defer pingCtxCancel()

	pool, err := dbservice.CreatePool(dbctx)
	if err != nil {
		lg.Error("failed create pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(pingCtx); err != nil {
		lg.Error("failed ping postgres", "err", err)
		os.Exit(1)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_URL"),
	})

	defer func() {
		_ = rdb.Close()
	}()

	if err := rdb.Ping(pingCtx).Err(); err != nil {
		lg.Error("failed ping redis", "err", err)
		os.Exit(1)
	}

	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		lg.Error("failed to listen", "err", err)
		os.Exit(1)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterTaskServiceServer(grpcServer, dbservice.NewGRPCServer(pool, lg, rdb))

	go func() {
		<-sysCtx.Done()
		lg.Info("shutting down server...")
		grpcServer.GracefulStop()
	}()

	if err := grpcServer.Serve(listener); err != nil {
		lg.Error("failed to serve grpc", "err", err)
		os.Exit(1)
	}

}
