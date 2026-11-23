package main

import (
	"ToDo/internal/dbservice"
	"ToDo/internal/logger"
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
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

	pool, err := dbservice.CreatePool(dbctx)
	if err != nil {
		lg.Error("failed create pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_URL"),
	})

	if err := rdb.Ping(dbctx).Err(); err != nil {
		lg.Error("failed ping redis", "err", err)
		os.Exit(1)
	}

	h := dbservice.NewHandler(pool, lg, rdb)

	r := mux.NewRouter()
	r.HandleFunc("/tasks", h.ListTasks).Methods("GET")
	r.HandleFunc("/tasks", h.CreateTask).Methods("POST")
	r.HandleFunc("/tasks", h.DoneTask).Methods("PATCH").Queries("id", "{id}")
	r.HandleFunc("/tasks", h.DeleteTask).Methods("DELETE").Queries("id", "{id}")

	if err := http.ListenAndServe(":8081", logger.Logging(r, lg)); err != nil {
		lg.Error("failed to start server", "err", err)
	}

}
