package battery

import (
	"fmt"
	"time"

	"lineuav/internal/store"
)

// CheckRecord is one persisted battery verdict.
type CheckRecord struct {
	DroneID   string    `json:"drone_id"`
	Percent   int       `json:"percent"`
	Allowed   bool      `json:"allowed"`
	CheckedAt time.Time `json:"checked_at"`
}

// History stores the latest battery check per drone.
type History struct {
	fs *store.FileStore
}

// NewHistory returns a battery history bound to the file store.
func NewHistory(fs *store.FileStore) *History { return &History{fs: fs} }

// Record persists a battery check verdict.
func (h *History) Record(droneID string, percent int, allowed bool) error {
	rec := CheckRecord{DroneID: droneID, Percent: percent, Allowed: allowed, CheckedAt: time.Now().UTC()}
	return h.fs.WriteJSON(rel(droneID), rec)
}

// Last returns the most recently recorded battery percentage, if any.
func (h *History) Last(droneID string) (int, bool, error) {
	var rec CheckRecord
	if !h.fs.Exists(rel(droneID)) {
		return 0, false, nil
	}
	if err := h.fs.ReadJSON(rel(droneID), &rec); err != nil {
		return 0, false, err
	}
	return rec.Percent, true, nil
}

// List returns all persisted battery checks.
func (h *History) List() ([]CheckRecord, error) {
	names, err := h.fs.ListDir("battery")
	if err != nil {
		return nil, err
	}
	out := make([]CheckRecord, 0, len(names))
	for _, name := range names {
		var rec CheckRecord
		if err := h.fs.ReadJSON(fmt.Sprintf("battery/%s", name), &rec); err != nil {
			continue
		}
		out = append(out, rec)
	}
	return out, nil
}

func rel(droneID string) string { return "battery/" + droneID + ".json" }
