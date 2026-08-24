package quota

import (
	"fmt"

	"lineuav/internal/store"
)

// Store persists quotas as JSON files.
type Store struct {
	fs *store.FileStore
}

// NewStore returns a quota store bound to the file store.
func NewStore(fs *store.FileStore) *Store { return &Store{fs: fs} }

// Save persists a quota record.
func (s *Store) Save(q Quota) error { return s.fs.WriteJSON(rel(q.TaskID), q) }

// Get loads one quota by task id.
func (s *Store) Get(taskID string) (Quota, error) {
	var q Quota
	if !s.fs.Exists(rel(taskID)) {
		return Quota{}, ErrQuotaNotFound
	}
	if err := s.fs.ReadJSON(rel(taskID), &q); err != nil {
		return Quota{}, err
	}
	return q, nil
}

// List returns all quotas.
func (s *Store) List() ([]Quota, error) {
	names, err := s.fs.ListDir("quotas")
	if err != nil {
		return nil, err
	}
	out := make([]Quota, 0, len(names))
	for _, name := range names {
		var q Quota
		if err := s.fs.ReadJSON(fmt.Sprintf("quotas/%s", name), &q); err != nil {
			continue
		}
		out = append(out, q)
	}
	return out, nil
}

// Exists reports whether a quota is registered.
func (s *Store) Exists(taskID string) bool { return s.fs.Exists(rel(taskID)) }

func rel(taskID string) string { return "quotas/" + taskID + ".json" }
