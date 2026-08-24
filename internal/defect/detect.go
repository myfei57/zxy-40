package defect

import (
	"lineuav/internal/media"
)

// Detector turns an uploaded image into an attributed, deduplicated defect.
type Detector struct {
	defects *Store
	media   *media.Store
	assign  *Assigner
	dedup   *Deduper
}

// NewDetector wires detection to media, assignment and dedup services.
func NewDetector(defects *Store, media *media.Store, assign *Assigner, dedup *Deduper) *Detector {
	return &Detector{defects: defects, media: media, assign: assign, dedup: dedup}
}

// Detect attributes a normalized detection box to the tower actually shot.
func (d *Detector) Detect(mediaID, lineID, kind, severity string, nx, ny, nw, nh float64) (Defect, bool, error) {
	m, err := d.media.Get(mediaID)
	if err != nil {
		return Defect{}, false, err
	}
	if kind == "" {
		return Defect{}, false, ErrEmptyKind
	}
	towerID, err := d.assign.TowerFor(lineID, m.RotationTag)
	if err != nil {
		return Defect{}, false, err
	}
	existing, ok, err := d.dedup.ExistsOpen(m.TaskID, towerID, kind)
	if err != nil {
		return Defect{}, false, err
	}
	if ok {
		return existing, false, nil
	}
	region := media.DefaultRegion(m.Width, m.Height)
	box := MapBox(nx, ny, nw, nh, region)
	if !box.Valid() {
		box = Box{}
	}
	rec := New(m.TaskID, towerID, kind, severity, box)
	if err := d.defects.Save(rec); err != nil {
		return Defect{}, false, err
	}
	return rec, true, nil
}
