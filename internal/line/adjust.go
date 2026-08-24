package line

import (
	"time"

	"lineuav/internal/tower"
)

// Adjuster applies structural changes to a line's tower sequence.
type Adjuster struct {
	lines  *Store
	towers *tower.Store
}

// NewAdjuster returns an adjuster that keeps line and tower records consistent.
func NewAdjuster(lines *Store, towers *tower.Store) *Adjuster {
	return &Adjuster{lines: lines, towers: towers}
}

// AddTower appends a tower to the line sequence and bumps the version. The
// tower must already be registered and belong to the line.
func (a *Adjuster) AddTower(lineID, towerID string) (Line, error) {
	item, err := a.lines.Get(lineID)
	if err != nil {
		return Line{}, err
	}
	t, err := a.towers.Get(towerID)
	if err != nil {
		return Line{}, err
	}
	if t.LineID != lineID {
		return Line{}, ErrTowerNotOnLine
	}
	if item.HasTower(towerID) {
		return item, nil
	}
	item.TowerIDs = append(item.TowerIDs, towerID)
	item.Version++
	item.UpdatedAt = time.Now().UTC()
	if err := a.lines.Save(item); err != nil {
		return Line{}, err
	}
	return item, nil
}

// RemoveTower drops a tower from the sequence, keeping the order of the rest.
func (a *Adjuster) RemoveTower(lineID, towerID string) (Line, error) {
	item, err := a.lines.Get(lineID)
	if err != nil {
		return Line{}, err
	}
	next := make([]string, 0, len(item.TowerIDs))
	for _, id := range item.TowerIDs {
		if id != towerID {
			next = append(next, id)
		}
	}
	item.TowerIDs = next
	item.Version++
	item.UpdatedAt = time.Now().UTC()
	if err := a.lines.Save(item); err != nil {
		return Line{}, err
	}
	return item, nil
}
