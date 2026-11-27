package main

import (
	"ToDo/internal/logger"
	"ToDo/internal/worker"
	"context"
	"fmt"
	"os"

	"github.com/segmentio/kafka-go"
)

func main() {
	wrkrCtx, wrkrCtxCancel := context.WithCancel(context.Background())
	defer wrkrCtxCancel()

	lg, file, err := logger.NewLogger("worker")
	if err != nil {
		fmt.Println("logger load err:", err)
		return
	}

	defer func() {
		_ = file.Close()
	}()

	if os.Getenv("KAFKA_URL") == "" {
		lg.Error("failed get env data, empty", "var", "KAFKA_URL")
		os.Exit(1)
	}

	consumer := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{os.Getenv("KAFKA_URL")},
		Topic:   "kafka-events",
		GroupID: "worker",
	})

	defer func() {
		_ = consumer.Close()
	}()

	c := worker.NewHandler(lg, consumer)
	c.ReadEvents(wrkrCtx)

}
