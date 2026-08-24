package ns

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Namespace groups transmission lines by administrative region.
type Namespace struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Region    string    `json:"region"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	ErrEmptyName   = errors.New("namespace name is empty")
	ErrEmptyRegion = errors.New("namespace region is empty")
	ErrNotFound    = errors.New("namespace not found")
)

// NewNamespace builds a namespace with a fresh identifier.
func NewNamespace(name, region string) Namespace {
	return Namespace{
		ID:        uuid.NewString(),
		Name:      name,
		Region:    region,
		CreatedAt: time.Now().UTC(),
	}
}

// Valid validates the required namespace fields.
func (n Namespace) Valid() error {
	if n.Name == "" {
		return ErrEmptyName
	}
	if n.Region == "" {
		return ErrEmptyRegion
	}
	return nil
}
