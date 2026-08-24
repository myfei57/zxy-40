package line

// Sequence reads the current tower sequence of a line from its persisted record.
type Sequence struct {
	store     *Store
	snapshots map[string][]string
}

// NewSequence returns a sequence reader bound to the line store.
func NewSequence(store *Store) *Sequence {
	return &Sequence{store: store, snapshots: make(map[string][]string)}
}

// Snapshot returns the tower sequence observed at the first plan of the line.
func (s *Sequence) Snapshot(lineID string) ([]string, error) {
	if ids, ok := s.snapshots[lineID]; ok {
		return ids, nil
	}
	ids, err := s.Current(lineID)
	if err != nil {
		return nil, err
	}
	s.snapshots[lineID] = ids
	return ids, nil
}

// Current returns the live tower sequence of the line.
func (s *Sequence) Current(lineID string) ([]string, error) {
	item, err := s.store.Get(lineID)
	if err != nil {
		return nil, err
	}
	if len(item.TowerIDs) == 0 {
		return nil, ErrNoTowers
	}
	return append([]string(nil), item.TowerIDs...), nil
}

// Version returns the current structural version of the line.
func (s *Sequence) Version(lineID string) (int, error) {
	item, err := s.store.Get(lineID)
	if err != nil {
		return 0, err
	}
	return item.Version, nil
}
