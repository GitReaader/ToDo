package main

import (
	"Study/Todo/internal/api"
	"Study/Todo/internal/logger"
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Env load err:", err)
		return
	}

	lg, file, err := logger.NewLogger("api")
	if err != nil {
		fmt.Println("logger load err:", err)
		return
	}

	defer file.Close()

	url := os.Getenv("DB_SERVICE_URL")
	a := api.NewHandler(url, lg)

	r := mux.NewRouter()
	r.HandleFunc("/list", a.ListTasks).Methods("GET")
	r.HandleFunc("/create", a.CreateTask).Methods("POST")
	r.HandleFunc("/done", a.DoneTask).Methods("PATCH").Queries("id", "{id}")
	r.HandleFunc("/delete", a.DeleteTask).Methods("DELETE").Queries("id", "{id}")

	if err := http.ListenAndServe(":8080", logger.Logging(r, lg)); err != nil {
		lg.Error("failed to start server", "err", err)
	}
}
