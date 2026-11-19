package main

import (
	"Study/Todo/internal/dbservice"
	"Study/Todo/internal/logger"
	"context"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {

	dbctx, dbctxCancel := context.WithCancel(context.Background())
	defer dbctxCancel()

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Env load err:", err)
		return
	}

	lg, file, err := logger.NewLogger("db")
	if err != nil {
		fmt.Println("logger load err:", err)
		return
	}

	defer file.Close()

	pool, err := dbservice.CreatePool(dbctx)
	if err != nil {
		lg.Error("Failed create pool", "err", err)
		return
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
