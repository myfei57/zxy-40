package drone

import (
	"fmt"

	"lineuav/internal/store"
)

// Store persists drones as JSON files.
type Store struct {
	fs *store.FileStore
}

// NewStore returns a drone store bound to the file store.
func NewStore(fs *store.FileStore) *Store { return &Store{fs: fs} }

// Save persists a drone record.
func (s *Store) Save(d Drone) error { return s.fs.WriteJSON(rel(d.ID), d) }

// Get loads one drone by id.
func (s *Store) Get(id string) (Drone, error) {
	var d Drone
	if !s.fs.Exists(rel(id)) {
		return Drone{}, ErrNotFound
	}
	if err := s.fs.ReadJSON(rel(id), &d); err != nil {
		return Drone{}, err
	}
	return d, nil
}

// List returns all drones.
func (s *Store) List() ([]Drone, error) {
	names, err := s.fs.ListDir("drones")
	if err != nil {
		return nil, err
	}
	out := make([]Drone, 0, len(names))
	for _, name := range names {
		var d Drone
		if err := s.fs.ReadJSON(fmt.Sprintf("drones/%s", name), &d); err != nil {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

func rel(id string) string { return "drones/" + id + ".json" }
