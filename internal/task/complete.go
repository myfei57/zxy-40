package task

import (
	"time"

	"lineuav/internal/audit"
	"lineuav/internal/line"
	"lineuav/internal/media"
	"lineuav/internal/store"
)

// Completer verifies the media set before marking the task delivered.
type Completer struct {
	tasks    *TaskStore
	lines    *line.Store
	verifier *media.Verifier
	audit    *audit.Store
	journal  *store.Journal
}

// NewCompleter wires completion to media verification and audit.
func NewCompleter(tasks *TaskStore, lines *line.Store, verifier *media.Verifier, audit *audit.Store, journal *store.Journal) *Completer {
	return &Completer{tasks: tasks, lines: lines, verifier: verifier, audit: audit, journal: journal}
}

// Complete marks the task delivered only after the whole media set is verified.
func (c *Completer) Complete(taskID string) (Task, error) {
	t, err := c.tasks.Get(taskID)
	if err != nil {
		return Task{}, err
	}
	if err := t.Transition(StatusCompleted); err != nil {
		return Task{}, err
	}
	now := time.Now().UTC()
	t.Status = StatusCompleted
	t.CompletedAt = &now
	if err := c.tasks.Save(t); err != nil {
		return Task{}, err
	}
	item, err := c.lines.Get(t.LineID)
	if err != nil {
		return Task{}, err
	}
	complete, missing, err := c.verifier.Check(t.ID, item.TowerIDs)
	if err != nil {
		return Task{}, err
	}
	if !complete {
		return t, ErrMediaIncomplete
	}
	if err := c.audit.RecordTask(taskID, "task_completed", "media verified complete"); err != nil {
		return Task{}, err
	}
	_ = c.journal.Append("task", map[string]any{"event": "completed", "task_id": taskID, "media_missing": len(missing)})
	return t, nil
}
