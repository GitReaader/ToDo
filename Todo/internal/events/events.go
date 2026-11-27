package events

import "time"

type Event struct {
	Timestamp time.Time
	Action    string
}

const (
	ActionDelete = "deleted"
	ActionDone   = "completed"
	ActionCreate = "created"
	ActionList   = "listed"
)
