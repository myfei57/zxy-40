package defect

import (
	"fmt"

	"lineuav/internal/line"
	"lineuav/internal/tower"
)

// Assigner attributes a rotation tag to the tower that was actually shot.
type Assigner struct {
	lines  *line.Store
	towers *tower.Store
}

// NewAssigner returns an assigner bound to line and tower stores.
func NewAssigner(lines *line.Store, towers *tower.Store) *Assigner {
	return &Assigner{lines: lines, towers: towers}
}

// TowerFor resolves the rotation tag into a tower of the line.
func (a *Assigner) TowerFor(lineID, tag string) (string, error) {
	item, err := a.lines.Get(lineID)
	if err != nil {
		return "", err
	}
	var index int
	if _, err := fmt.Sscanf(tag, "R%d", &index); err != nil {
		return "", fmt.Errorf("invalid rotation tag %q", tag)
	}
	// TagFor emits R{idx+1} (one-based), so subtract one to recover the
	// zero-based sequence index of the tower that was actually shot.
	position := index - 1
	if position < 0 || position >= len(item.TowerIDs) {
		return "", tower.ErrNotFound
	}
	return item.TowerIDs[position], nil
}
