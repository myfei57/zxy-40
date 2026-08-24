package route

import (
	"fmt"

	"lineuav/internal/store"
)

// Store persists planned routes; Save writes the route durably before returning.
type Store struct {
	fs         *store.FileStore
	registered map[string]bool
}

// NewStore returns a route store bound to the file store.
func NewStore(fs *store.FileStore) *Store {
	return &Store{fs: fs, registered: make(map[string]bool)}
}

// Save writes the route record to disk.
func (s *Store) Save(r Route) error {
	s.registered[r.ID] = true
	return s.fs.WriteJSON(rel(r.ID), r)
}

// Get loads one route by id.
func (s *Store) Get(id string) (Route, error) {
	var r Route
	if !s.fs.Exists(rel(id)) {
		return Route{}, ErrRouteMissing
	}
	if err := s.fs.ReadJSON(rel(id), &r); err != nil {
		return Route{}, err
	}
	return r, nil
}

// Durable reports whether the route file has actually been written to disk.
func (s *Store) Durable(id string) bool {
	return s.fs.Exists(rel(id))
}

// Exists reports whether the route is registered in memory or on disk.
func (s *Store) Exists(id string) bool {
	return s.registered[id] || s.fs.Exists(rel(id))
}

// List returns all persisted routes.
func (s *Store) List() ([]Route, error) {
	names, err := s.fs.ListDir("routes")
	if err != nil {
		return nil, err
	}
	out := make([]Route, 0, len(names))
	for _, name := range names {
		var r Route
		if err := s.fs.ReadJSON(fmt.Sprintf("routes/%s", name), &r); err != nil {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

// Delete removes a route record from disk.
func (s *Store) Delete(id string) error { return s.fs.Remove(rel(id)) }

func rel(id string) string { return "routes/" + id + ".json" }
