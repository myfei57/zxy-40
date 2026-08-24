package line

import (
	"fmt"

	"lineuav/internal/store"
)

// Store persists transmission lines as JSON files.
type Store struct {
	fs *store.FileStore
}

// NewStore returns a line store bound to the file store.
func NewStore(fs *store.FileStore) *Store { return &Store{fs: fs} }

// Save persists a line record.
func (s *Store) Save(item Line) error {
	return s.fs.WriteJSON(rel(item.ID), item)
}

// Get loads one line by id.
func (s *Store) Get(id string) (Line, error) {
	var item Line
	if !s.fs.Exists(rel(id)) {
		return Line{}, ErrNotFound
	}
	if err := s.fs.ReadJSON(rel(id), &item); err != nil {
		return Line{}, err
	}
	return item, nil
}

// List returns all lines.
func (s *Store) List() ([]Line, error) {
	names, err := s.fs.ListDir("lines")
	if err != nil {
		return nil, err
	}
	out := make([]Line, 0, len(names))
	for _, name := range names {
		var item Line
		if err := s.fs.ReadJSON(fmt.Sprintf("lines/%s", name), &item); err != nil {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Exists reports whether a line is registered.
func (s *Store) Exists(id string) bool { return s.fs.Exists(rel(id)) }

func rel(id string) string { return "lines/" + id + ".json" }
