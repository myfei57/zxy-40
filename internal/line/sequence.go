package line

// Sequence reads the current tower sequence of a line from its persisted record.
type Sequence struct {
	store *Store
}

// NewSequence returns a sequence reader bound to the line store.
func NewSequence(store *Store) *Sequence {
	return &Sequence{store: store}
}

// Snapshot returns the current tower sequence of the line. It reads the live
// sequence from the persisted line record on every call so that structural
// adjustments (e.g. a newly inserted tower) are reflected by the next plan
// instead of the sequence observed at the first plan.
func (s *Sequence) Snapshot(lineID string) ([]string, error) {
	return s.Current(lineID)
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
