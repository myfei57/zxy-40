package task

import "lineuav/internal/store"

// Pauser suspends an executing task.
type Pauser struct {
	tasks   *TaskStore
	journal *store.Journal
}

// NewPauser returns a pauser bound to the task store.
func NewPauser(tasks *TaskStore, journal *store.Journal) *Pauser {
	return &Pauser{tasks: tasks, journal: journal}
}

// Pause moves an executing or resumed task into paused state.
func (p *Pauser) Pause(taskID string) (Task, error) {
	t, err := p.tasks.Get(taskID)
	if err != nil {
		return Task{}, err
	}
	if err := t.Transition(StatusPaused); err != nil {
		return Task{}, err
	}
	t.Status = StatusPaused
	if err := p.tasks.Save(t); err != nil {
		return Task{}, err
	}
	_ = p.journal.Append("task", map[string]any{"event": "paused", "task_id": taskID})
	return t, nil
}
