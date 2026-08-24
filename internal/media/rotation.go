package media

import (
	"fmt"

	"lineuav/internal/line"
	"lineuav/internal/tower"
)

// Rotation maps towers to directional rotation tags used during the sweep and
// back to towers during defect attribution.
type Rotation struct {
	lines  *line.Store
	towers *tower.Store
}

// NewRotation returns a rotation mapper bound to line and tower stores.
func NewRotation(lines *line.Store, towers *tower.Store) *Rotation {
	return &Rotation{lines: lines, towers: towers}
}

// TagFor returns the rotation tag of a tower inside its line sequence.
func (r *Rotation) TagFor(lineID, towerID string) (string, error) {
	seq, err := r.currentSequence(lineID)
	if err != nil {
		return "", err
	}
	for idx, id := range seq {
		if id == towerID {
			return fmt.Sprintf("R%d", idx+1), nil
		}
	}
	return "", tower.ErrNotFound
}

func (r *Rotation) currentSequence(lineID string) ([]string, error) {
	item, err := r.lines.Get(lineID)
	if err != nil {
		return nil, err
	}
	return append([]string(nil), item.TowerIDs...), nil
}
