package route

import "lineuav/internal/tower"

// DefaultClearance is the vertical margin kept above a tower top during the sweep.
const DefaultClearance = 20.0

// Altitude computes the flight altitude at which a tower should be inspected.
type Altitude struct {
	towers *tower.Store
}

// NewAltitude returns an altitude calculator bound to the tower store.
func NewAltitude(towers *tower.Store) *Altitude { return &Altitude{towers: towers} }

// For returns the inspection altitude above the current tower height.
func (a *Altitude) For(towerID string) (float64, error) {
	t, err := a.towers.Get(towerID)
	if err != nil {
		return 0, err
	}
	return t.Height + DefaultClearance, nil
}
