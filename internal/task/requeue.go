package task

import (
	"lineuav/internal/defect"
	"lineuav/internal/store"
)

// Requeuer schedules a re-inspection without duplicating open defects.
type Requeuer struct {
	tasks   *TaskStore
	defects *defect.Store
	dedup   *defect.Deduper
	journal *store.Journal
}

// NewRequeuer wires requeue to the defect dedup service.
func NewRequeuer(tasks *TaskStore, defects *defect.Store, dedup *defect.Deduper, journal *store.Journal) *Requeuer {
	return &Requeuer{tasks: tasks, defects: defects, dedup: dedup, journal: journal}
}

// Requeue schedules a re-inspection of a tower, skipping an existing open defect.
func (r *Requeuer) Requeue(taskID, towerID, kind string) (defect.Defect, error) {
	t, err := r.tasks.Get(taskID)
	if err != nil {
		return defect.Defect{}, err
	}
	existing, ok, err := r.dedup.ExistsOpen(taskID, towerID, kind)
	if err != nil {
		return defect.Defect{}, err
	}
	if ok {
		return existing, nil
	}
	rec := defect.New(taskID, towerID, kind, "medium", defect.Box{})
	if err := r.defects.Save(rec); err != nil {
		return defect.Defect{}, err
	}
	t.RequeueCount++
	if err := r.tasks.Save(t); err != nil {
		return defect.Defect{}, err
	}
	_ = r.journal.Append("task", map[string]any{"event": "requeued", "task_id": taskID, "tower_id": towerID, "kind": kind})
	return rec, nil
}
