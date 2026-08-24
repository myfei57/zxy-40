package tower

import (
	"fmt"

	"lineuav/internal/store"
)

// Store persists towers as JSON files.
type Store struct {
	fs *store.FileStore
}

// NewStore returns a tower store bound to the file store.
func NewStore(fs *store.FileStore) *Store { return &Store{fs: fs} }

// Save persists a tower record.
func (s *Store) Save(t Tower) error { return s.fs.WriteJSON(rel(t.ID), t) }

// Get loads one tower by id.
func (s *Store) Get(id string) (Tower, error) {
	var t Tower
	if !s.fs.Exists(rel(id)) {
		return Tower{}, ErrNotFound
	}
	if err := s.fs.ReadJSON(rel(id), &t); err != nil {
		return Tower{}, err
	}
	return t, nil
}

// List returns all towers.
func (s *Store) List() ([]Tower, error) {
	names, err := s.fs.ListDir("towers")
	if err != nil {
		return nil, err
	}
	out := make([]Tower, 0, len(names))
	for _, name := range names {
		var t Tower
		if err := s.fs.ReadJSON(fmt.Sprintf("towers/%s", name), &t); err != nil {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

// ListByLine returns the towers belonging to a line.
func (s *Store) ListByLine(lineID string) ([]Tower, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Tower, 0, len(all))
	for _, t := range all {
		if t.LineID == lineID {
			out = append(out, t)
		}
	}
	return out, nil
}

func rel(id string) string { return "towers/" + id + ".json" }
