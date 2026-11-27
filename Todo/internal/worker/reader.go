package worker

import (
	"ToDo/internal/events"
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

type Handler struct {
	lg       *slog.Logger
	consumer *kafka.Reader
}

func NewHandler(lg *slog.Logger, consumer *kafka.Reader) *Handler {
	return &Handler{
		lg:       lg,
		consumer: consumer,
	}
}

func (h *Handler) ReadEvents(ctx context.Context) {
	for {
		event := events.Event{}

		msg, err := h.consumer.ReadMessage(ctx)
		if errors.Is(err, context.Canceled) {
			h.lg.Info("stopped with use context", "err", err)
			return
		}
		if err != nil {
			h.lg.Error("failed read message", "err", err)
			continue
		}

		if err := json.Unmarshal(msg.Value, &event); err != nil {
			h.lg.Error("failed decode event", "err", err)
			continue
		}

		h.lg.Info("task event", "time", event.Timestamp, "action", event.Action)
	}
}
