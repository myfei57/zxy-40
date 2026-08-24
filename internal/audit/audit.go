package audit

import (
	"time"

	"github.com/google/uuid"
)

// Event is one durable audit trail entry.
type Event struct {
	ID     string    `json:"id"`
	TaskID string    `json:"task_id"`
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
	At     time.Time `json:"at"`
}

// NewEvent builds an audit event with a fresh identifier.
func NewEvent(taskID, kind, detail string) Event {
	return Event{
		ID:     uuid.NewString(),
		TaskID: taskID,
		Kind:   kind,
		Detail: detail,
		At:     time.Now().UTC(),
	}
}
