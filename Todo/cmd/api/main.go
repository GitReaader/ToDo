package main

import (
	"Study/Todo/internal/api"
	"Study/Todo/internal/logger"
	"fmt"
	"log"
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

	loggFunc, file, err := logger.NewLogger("db")
	if err != nil {
		fmt.Println("logger load err:", err)
		return
	}

	defer file.Close()

	url := os.Getenv("DB_SERVICE_URL")
	a := api.NewHandler(url)

	r := mux.NewRouter()
	r.HandleFunc("/list", a.ListTasks).Methods("GET")
	r.HandleFunc("/create", a.CreateTask).Methods("POST")
	r.HandleFunc("/done", a.DoneTask).Methods("PATCH").Queries("id", "{id}")
	r.HandleFunc("/delete", a.DeleteTask).Methods("DELETE").Queries("id", "{id}")

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Printf("failed to start server: %v", err)
	}
}
