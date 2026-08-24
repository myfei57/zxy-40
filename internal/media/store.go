package media

import (
	"fmt"

	"lineuav/internal/store"
)

// Store persists media records as JSON files.
type Store struct {
	fs *store.FileStore
}

// NewStore returns a media store bound to the file store.
func NewStore(fs *store.FileStore) *Store { return &Store{fs: fs} }

// Save persists a media record.
func (s *Store) Save(m Media) error { return s.fs.WriteJSON(rel(m.ID), m) }

// Get loads one media record by id.
func (s *Store) Get(id string) (Media, error) {
	var m Media
	if !s.fs.Exists(rel(id)) {
		return Media{}, ErrNotFound
	}
	if err := s.fs.ReadJSON(rel(id), &m); err != nil {
		return Media{}, err
	}
	return m, nil
}

// List returns all media records.
func (s *Store) List() ([]Media, error) {
	names, err := s.fs.ListDir("media")
	if err != nil {
		return nil, err
	}
	out := make([]Media, 0, len(names))
	for _, name := range names {
		var m Media
		if err := s.fs.ReadJSON(fmt.Sprintf("media/%s", name), &m); err != nil {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

// ListByTask returns the media records uploaded for one task.
func (s *Store) ListByTask(taskID string) ([]Media, error) {
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]Media, 0, len(all))
	for _, m := range all {
		if m.TaskID == taskID {
			out = append(out, m)
		}
	}
	return out, nil
}

func rel(id string) string { return "media/" + id + ".json" }
