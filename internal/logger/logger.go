package logger

import (
	"log/slog"
	"os"
)

func NewLogger(service string) (*slog.Logger, *os.File, error) {
	file, err := os.OpenFile("logs/"+service+"_logs.txt", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, nil, err
	}

	logger := slog.New(slog.NewTextHandler(file, nil))

	return logger, file, nil
}
