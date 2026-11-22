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

	pool, err := dbservice.CreatePool(dbctx)
	if err != nil {
		lg.Error("failed create pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	h := dbservice.NewHandler(pool, lg)

	r := mux.NewRouter()
	r.HandleFunc("/tasks", h.ListTasks).Methods("GET")
	r.HandleFunc("/tasks", h.CreateTask).Methods("POST")
	r.HandleFunc("/tasks", h.DoneTask).Methods("PATCH").Queries("id", "{id}")
	r.HandleFunc("/tasks", h.DeleteTask).Methods("DELETE").Queries("id", "{id}")

	if err := http.ListenAndServe(":8081", logger.Logging(r, lg)); err != nil {
		lg.Error("failed to start server", "err", err)
	}

}
