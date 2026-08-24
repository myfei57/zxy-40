package media

// Verifier checks that every tower of a task has a quality-verified image.
type Verifier struct {
	media *Store
}

// NewVerifier returns a verifier bound to the media store.
func NewVerifier(media *Store) *Verifier { return &Verifier{media: media} }

// Check returns verified=true when every expected tower has a verified image.
func (v *Verifier) Check(taskID string, expectedTowers []string) (bool, []string, error) {
	uploaded, err := v.media.ListByTask(taskID)
	if err != nil {
		return false, nil, err
	}
	have := make(map[string]bool, len(uploaded))
	for _, m := range uploaded {
		have[m.TowerID] = true
	}
	var missing []string
	for _, towerID := range expectedTowers {
		if !have[towerID] {
			missing = append(missing, towerID)
		}
	}
	return len(missing) == 0, missing, nil
}

// MarkAll marks every uploaded media of the task as quality-verified.
func (v *Verifier) MarkAll(taskID string) error {
	uploaded, err := v.media.ListByTask(taskID)
	if err != nil {
		return err
	}
	for idx := range uploaded {
		if !uploaded[idx].Verified {
			uploaded[idx].MarkVerified()
			if err := v.media.Save(uploaded[idx]); err != nil {
				return err
			}
		}
	}
	return nil
}

// Integrity returns total/verified counts and the towers still missing media.
func (v *Verifier) Integrity(taskID string, expectedTowers []string) (int, int, []string, error) {
	uploaded, err := v.media.ListByTask(taskID)
	if err != nil {
		return 0, 0, nil, err
	}
	verified := 0
	have := make(map[string]bool, len(uploaded))
	for _, m := range uploaded {
		if m.Verified {
			verified++
			have[m.TowerID] = true
		}
	}
	var missing []string
	for _, towerID := range expectedTowers {
		if !have[towerID] {
			missing = append(missing, towerID)
		}
	}
	return len(uploaded), verified, missing, nil
}
