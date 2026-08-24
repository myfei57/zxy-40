package defect

import (
	"fmt"

	"lineuav/internal/store"
)

// Store persists defects as JSON files.
type Store struct {
	fs *store.FileStore
}

// NewStore returns a defect store bound to the file store.
func NewStore(fs *store.FileStore) *Store { return &Store{fs: fs} }

// Save persists a defect record.
func (s *Store) Save(d Defect) error { return s.fs.WriteJSON(rel(d.ID), d) }

// Get loads one defect by id.
func (s *Store) Get(id string) (Defect, error) {
	var d Defect
	if !s.fs.Exists(rel(id)) {
		return Defect{}, ErrNotFound
	}
	if err := s.fs.ReadJSON(rel(id), &d); err != nil {
		return Defect{}, err
	}
	return d, nil
}

// List returns all defects.
func (s *Store) List() ([]Defect, error) {
	names, err := s.fs.ListDir("defects")
	if err != nil {
		return nil, err
	}
	out := make([]Defect, 0, len(names))
	for _, name := range names {
		var d Defect
		if err := s.fs.ReadJSON(fmt.Sprintf("defects/%s", name), &d); err != nil {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

// ListByTask returns the defects recorded for one task.
func (s *Store) ListByTask(taskID string) ([]Defect, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Defect, 0, len(all))
	for _, d := range all {
		if d.TaskID == taskID {
			out = append(out, d)
		}
	}
	return out, nil
}

// CountByTower returns the number of defects for one tower of a task.
func (s *Store) CountByTower(taskID, towerID string) (int, error) {
	all, err := s.ListByTask(taskID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, d := range all {
		if d.TowerID == towerID {
			count++
		}
	}
	return count, nil
}

func rel(id string) string { return "defects/" + id + ".json" }
