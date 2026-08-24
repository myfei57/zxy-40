package defect

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	// StatusOpen marks a defect awaiting review.
	StatusOpen = "open"
	// StatusResolved marks a defect closed by inspection.
	StatusResolved = "resolved"
)

// Box is a pixel-space bounding box inside an image.
type Box struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// Defect is one detected component fault attributed to a tower.
type Defect struct {
	ID           string    `json:"id"`
	TaskID       string    `json:"task_id"`
	TowerID      string    `json:"tower_id"`
	Kind         string    `json:"kind"`
	Severity     string    `json:"severity"`
	Box          Box       `json:"box"`
	Status       string    `json:"status"`
	RequeueCount int       `json:"requeue_count"`
	CreatedAt    time.Time `json:"created_at"`
}

var (
	ErrNotFound  = errors.New("defect not found")
	ErrEmptyKind = errors.New("defect kind is empty")
)

// New builds an open defect record with a fresh identifier.
func New(taskID, towerID, kind, severity string, box Box) Defect {
	return Defect{
		ID:        uuid.NewString(),
		TaskID:    taskID,
		TowerID:   towerID,
		Kind:      kind,
		Severity:  severity,
		Box:       box,
		Status:    StatusOpen,
		CreatedAt: time.Now().UTC(),
	}
}
