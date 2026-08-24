package quota

import (
	"errors"
	"time"
)

// Quota is the per-task image upload allowance.
type Quota struct {
	TaskID    string    `json:"task_id"`
	Max       int       `json:"max"`
	Used      int       `json:"used"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrQuotaNotFound = errors.New("quota not found")
	ErrQuotaFull     = errors.New("quota exhausted")
)

// New builds an empty quota for a task.
func New(taskID string, max int) Quota {
	return Quota{TaskID: taskID, Max: max, Used: 0, UpdatedAt: time.Now().UTC()}
}

// Full reports whether the quota is exhausted.
func (q Quota) Full() bool { return q.Used >= q.Max }
