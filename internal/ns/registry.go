package ns

import (
	"fmt"

	"lineuav/internal/store"
)

// Registry manages namespaces persisted as JSON files.
type Registry struct {
	fs *store.FileStore
}

// NewRegistry returns a namespace registry bound to the file store.
func NewRegistry(fs *store.FileStore) *Registry { return &Registry{fs: fs} }

// Create validates and persists a new namespace.
func (r *Registry) Create(name, region string) (Namespace, error) {
	item := NewNamespace(name, region)
	if err := item.Valid(); err != nil {
		return Namespace{}, err
	}
	if err := r.Save(item); err != nil {
		return Namespace{}, err
	}
	return item, nil
}

// Save persists a namespace record.
func (r *Registry) Save(item Namespace) error {
	return r.fs.WriteJSON(rel(item.ID), item)
}

// Get loads one namespace by id.
func (r *Registry) Get(id string) (Namespace, error) {
	var item Namespace
	if !r.fs.Exists(rel(id)) {
		return Namespace{}, ErrNotFound
	}
	if err := r.fs.ReadJSON(rel(id), &item); err != nil {
		return Namespace{}, err
	}
	return item, nil
}

// List returns all namespaces in creation order.
func (r *Registry) List() ([]Namespace, error) {
	names, err := r.fs.ListDir("namespaces")
	if err != nil {
		return nil, err
	}
	out := make([]Namespace, 0, len(names))
	for _, name := range names {
		var item Namespace
		if err := r.fs.ReadJSON(fmt.Sprintf("namespaces/%s", name), &item); err != nil {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Count returns the number of registered namespaces.
func (r *Registry) Count() (int, error) {
	names, err := r.fs.ListDir("namespaces")
	if err != nil {
		return 0, err
	}
	return len(names), nil
}

// Exists reports whether a namespace is registered.
func (r *Registry) Exists(id string) bool {
	return r.fs.Exists(rel(id))
}

func rel(id string) string { return "namespaces/" + id + ".json" }
