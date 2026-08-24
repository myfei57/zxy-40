package defect

// Deduper prevents duplicate defect records for the same tower and kind.
type Deduper struct {
	defects *Store
}

// NewDeduper returns a deduper bound to the defect store.
func NewDeduper(defects *Store) *Deduper { return &Deduper{defects: defects} }

// ExistsOpen reports whether an open defect already covers the tower and kind.
func (d *Deduper) ExistsOpen(taskID, towerID, kind string) (Defect, bool, error) {
	all, err := d.defects.ListByTask(taskID)
	if err != nil {
		return Defect{}, false, err
	}
	for _, rec := range all {
		if rec.Status == StatusOpen && rec.TowerID == towerID && rec.Kind == kind {
			return rec, true, nil
		}
	}
	return Defect{}, false, nil
}

// Resolve marks a defect as resolved.
func (d *Deduper) Resolve(defectID string) (Defect, error) {
	rec, err := d.defects.Get(defectID)
	if err != nil {
		return Defect{}, err
	}
	rec.Status = StatusResolved
	if err := d.defects.Save(rec); err != nil {
		return Defect{}, err
	}
	return rec, nil
}
