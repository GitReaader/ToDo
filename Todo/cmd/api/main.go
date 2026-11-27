package main

import (
	"ToDo/internal/api"
	"ToDo/internal/logger"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"
)

func main() {
	lg, file, err := logger.NewLogger("api")
	if err != nil {
		fmt.Println("logger load err:", err)
		return
	}

	defer func() {
		_ = file.Close()
	}()

	_ = godotenv.Load()
	if os.Getenv("DB_SERVICE_URL") == "" {
		lg.Error("failed get env data, empty", "var", "DB_SERVICE_URL")
		os.Exit(1)
	}

	client := &http.Client{Timeout: 5 * time.Second}

	if os.Getenv("KAFKA_URL") == "" {
		lg.Error("failed get env data, empty", "var", "KAFKA_URL")
		os.Exit(1)
	}

	producer := &kafka.Writer{
		Addr:                   kafka.TCP(os.Getenv("KAFKA_URL")),
		Topic:                  "kafka-events",
		WriteTimeout:           3 * time.Second,
		AllowAutoTopicCreation: true,
		BatchTimeout:           10 * time.Millisecond,
	}

	defer func() {
		_ = producer.Close()
	}()

	url := os.Getenv("DB_SERVICE_URL")
	a := api.NewHandler(url, lg, client, producer)

	r := mux.NewRouter()
	r.HandleFunc("/list", a.ListTasks).Methods("GET")
	r.HandleFunc("/create", a.CreateTask).Methods("POST")
	r.HandleFunc("/done", a.DoneTask).Methods("PATCH").Queries("id", "{id}")
	r.HandleFunc("/delete", a.DeleteTask).Methods("DELETE").Queries("id", "{id}")

	if err := http.ListenAndServe(":8080", logger.Logging(r, lg)); err != nil {
		lg.Error("failed to start server", "err", err)
	}
}
