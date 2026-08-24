package task

import (
	"fmt"

	"lineuav/internal/store"
)

// TaskStore persists tasks as JSON files.
type TaskStore struct {
	fs *store.FileStore
}

// NewStore returns a task store bound to the file store.
func NewStore(fs *store.FileStore) *TaskStore { return &TaskStore{fs: fs} }

// Save persists a task record.
func (s *TaskStore) Save(t Task) error { return s.fs.WriteJSON(rel(t.ID), t) }

// Get loads one task by id.
func (s *TaskStore) Get(id string) (Task, error) {
	var t Task
	if !s.fs.Exists(rel(id)) {
		return Task{}, ErrNotFound
	}
	if err := s.fs.ReadJSON(rel(id), &t); err != nil {
		return Task{}, err
	}
	return t, nil
}

// List returns all tasks.
func (s *TaskStore) List() ([]Task, error) {
	names, err := s.fs.ListDir("tasks")
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(names))
	for _, name := range names {
		var t Task
		if err := s.fs.ReadJSON(fmt.Sprintf("tasks/%s", name), &t); err != nil {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

// ListByLine returns the tasks planned for one line.
func (s *TaskStore) ListByLine(lineID string) ([]Task, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(all))
	for _, t := range all {
		if t.LineID == lineID {
			out = append(out, t)
		}
	}
	return out, nil
}

func rel(id string) string { return "tasks/" + id + ".json" }
