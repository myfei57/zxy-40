package task

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Status is the inspection task lifecycle state.
type Status string

const (
	StatusPending   Status = "pending"
	StatusLaunched  Status = "launched"
	StatusExecuting Status = "executing"
	StatusPaused    Status = "paused"
	StatusResumed   Status = "resumed"
	StatusCompleted Status = "completed"
)

// Task is one inspection sweep over a line with a planned route and drone.
type Task struct {
	ID           string     `json:"id"`
	LineID       string     `json:"line_id"`
	RouteID      string     `json:"route_id"`
	DroneID      string     `json:"drone_id"`
	Status       Status     `json:"status"`
	Cursor       int        `json:"cursor"`
	RequeueCount int        `json:"requeue_count"`
	CreatedAt    time.Time  `json:"created_at"`
	LaunchedAt   *time.Time `json:"launched_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

var (
	ErrNotFound        = errors.New("task not found")
	ErrBadTransition   = errors.New("task status transition is not allowed")
	ErrRouteMissing    = errors.New("task route is missing")
	ErrRouteNotDurable = errors.New("task route is not durable")
	ErrMediaIncomplete = errors.New("task media set is incomplete")
)

// NewTask builds a pending task with a fresh identifier.
func NewTask(lineID, droneID string) Task {
	return Task{
		ID:        uuid.NewString(),
		LineID:    lineID,
		DroneID:   droneID,
		Status:    StatusPending,
		CreatedAt: time.Now().UTC(),
	}
}

// Transition validates the lifecycle state machine.
func (t *Task) Transition(to Status) error {
	switch to {
	case StatusLaunched:
		if t.Status != StatusPending {
			return fmt.Errorf("%w: %s -> launched", ErrBadTransition, t.Status)
		}
	case StatusExecuting:
		if t.Status != StatusLaunched && t.Status != StatusResumed {
			return fmt.Errorf("%w: %s -> executing", ErrBadTransition, t.Status)
		}
	case StatusPaused:
		if t.Status != StatusExecuting && t.Status != StatusResumed {
			return fmt.Errorf("%w: %s -> paused", ErrBadTransition, t.Status)
		}
	case StatusResumed:
		if t.Status != StatusPaused {
			return fmt.Errorf("%w: %s -> resumed", ErrBadTransition, t.Status)
		}
	case StatusCompleted:
		if t.Status != StatusExecuting && t.Status != StatusResumed && t.Status != StatusPaused {
			return fmt.Errorf("%w: %s -> completed", ErrBadTransition, t.Status)
		}
	default:
		return fmt.Errorf("%w: unknown status %s", ErrBadTransition, to)
	}
	return nil
}
