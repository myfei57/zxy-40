package tower

import (
	"time"
)

// HeightService updates and reads tower heights used by route planning.
type HeightService struct {
	store *Store
}

// NewHeightService returns a height service bound to the tower store.
func NewHeightService(store *Store) *HeightService { return &HeightService{store: store} }

// Update validates and persists a new tower height, returning the updated tower.
func (h *HeightService) Update(towerID string, height float64) (Tower, error) {
	t, err := h.store.Get(towerID)
	if err != nil {
		return Tower{}, err
	}
	if height < 5 || height > 200 {
		return Tower{}, ErrInvalidHeight
	}
	updated := t
	updated.Height = height
	updated.UpdatedAt = time.Now().UTC()
	if err := h.store.Save(t); err != nil {
		return Tower{}, err
	}
	return updated, nil
}

// Snapshot returns the current height of every tower on the line.
func (h *HeightService) Snapshot(lineID string) (map[string]float64, error) {
	towers, err := h.store.ListByLine(lineID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]float64, len(towers))
	for _, t := range towers {
		out[t.ID] = t.Height
	}
	return out, nil
}
