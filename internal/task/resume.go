package task

import (
	"lineuav/internal/line"
	"lineuav/internal/media"
	"lineuav/internal/store"
)

// Resumer backfills un-transmitted media before continuing a paused task.
type Resumer struct {
	tasks    *TaskStore
	lines    *line.Store
	backlog  *media.Backlog
	verifier *media.Verifier
	journal  *store.Journal
}

// NewResumer wires resume to line, media backlog and verification.
func NewResumer(tasks *TaskStore, lines *line.Store, backlog *media.Backlog, verifier *media.Verifier, journal *store.Journal) *Resumer {
	return &Resumer{tasks: tasks, lines: lines, backlog: backlog, verifier: verifier, journal: journal}
}

// Resume re-transmits every missing tower image before continuing the sweep.
func (r *Resumer) Resume(taskID string) (Task, error) {
	t, err := r.tasks.Get(taskID)
	if err != nil {
		return Task{}, err
	}
	if err := t.Transition(StatusResumed); err != nil {
		return Task{}, err
	}
	item, err := r.lines.Get(t.LineID)
	if err != nil {
		return Task{}, err
	}
	missing, err := r.backlog.Pending(taskID, item.TowerIDs)
	if err != nil {
		return Task{}, err
	}
	for _, towerID := range missing {
		if _, err := r.backlog.Reupload(taskID, towerID, t.LineID, 1280, 720); err != nil {
			return Task{}, err
		}
	}
	if err := r.verifier.MarkAll(taskID); err != nil {
		return Task{}, err
	}
	t.Status = StatusResumed
	if err := t.Transition(StatusExecuting); err != nil {
		return Task{}, err
	}
	t.Status = StatusExecuting
	if err := r.tasks.Save(t); err != nil {
		return Task{}, err
	}
	_ = r.journal.Append("task", map[string]any{"event": "resumed", "task_id": taskID, "backfilled": len(missing)})
	return t, nil
}
