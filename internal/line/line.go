package line

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Line is a transmission line with an ordered tower sequence. The version
// bumps on every structural adjustment of the sequence.
type Line struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Name        string    `json:"name"`
	Version     int       `json:"version"`
	TowerIDs    []string  `json:"tower_ids"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var (
	ErrNotFound       = errors.New("line not found")
	ErrEmptyName      = errors.New("line name is empty")
	ErrNoNamespace    = errors.New("line has no namespace")
	ErrNoTowers       = errors.New("line has no towers")
	ErrTowerNotOnLine = errors.New("tower does not belong to the line")
)

// NewLine builds a line with an initial version of one.
func NewLine(namespaceID, name string) Line {
	return Line{
		ID:          uuid.NewString(),
		NamespaceID: namespaceID,
		Name:        name,
		Version:     1,
		TowerIDs:    []string{},
		UpdatedAt:   time.Now().UTC(),
	}
}

// Valid validates the required line fields.
func (l Line) Valid() error {
	if l.Name == "" {
		return ErrEmptyName
	}
	if l.NamespaceID == "" {
		return ErrNoNamespace
	}
	return nil
}

// HasTower reports whether the tower is part of the line sequence.
func (l Line) HasTower(towerID string) bool {
	for _, id := range l.TowerIDs {
		if id == towerID {
			return true
		}
	}
	return false
}
