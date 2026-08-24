package drone

import (
	"time"

	"lineuav/internal/store"
)

// Telemetry applies live state changes reported by the aircraft.
type Telemetry struct {
	store   *Store
	journal *store.Journal
}

// NewTelemetry returns a telemetry service bound to the drone store.
func NewTelemetry(store *Store, journal *store.Journal) *Telemetry {
	return &Telemetry{store: store, journal: journal}
}

// UpdateBattery records a fresh battery percentage from the drone.
func (t *Telemetry) UpdateBattery(droneID string, percent int) (Drone, error) {
	d, err := t.store.Get(droneID)
	if err != nil {
		return Drone{}, err
	}
	if percent < 0 || percent > 100 {
		return Drone{}, ErrInvalidBattery
	}
	d.BatteryPercent = percent
	d.UpdatedAt = time.Now().UTC()
	if err := t.store.Save(d); err != nil {
		return Drone{}, err
	}
	_ = t.journal.Append("drone", map[string]any{"event": "battery", "drone_id": droneID, "percent": percent})
	return d, nil
}

// Land brings a flying drone back to ground.
func (t *Telemetry) Land(droneID string) (Drone, error) {
	d, err := t.store.Get(droneID)
	if err != nil {
		return Drone{}, err
	}
	if d.Status != StatusFlying {
		return Drone{}, ErrNotFlying
	}
	d.Status = StatusGrounded
	d.UpdatedAt = time.Now().UTC()
	if err := t.store.Save(d); err != nil {
		return Drone{}, err
	}
	_ = t.journal.Append("drone", map[string]any{"event": "landed", "drone_id": droneID})
	return d, nil
}

// Abort marks an airborne drone as aborted mid-route.
func (t *Telemetry) Abort(droneID string) (Drone, error) {
	d, err := t.store.Get(droneID)
	if err != nil {
		return Drone{}, err
	}
	if d.Status != StatusFlying {
		return Drone{}, ErrNotFlying
	}
	d.Status = StatusAborted
	d.UpdatedAt = time.Now().UTC()
	if err := t.store.Save(d); err != nil {
		return Drone{}, err
	}
	_ = t.journal.Append("drone", map[string]any{"event": "aborted", "drone_id": droneID})
	return d, nil
}

// EnterMaintenance sends a grounded drone into the maintenance bay.
func (t *Telemetry) EnterMaintenance(droneID string) (Drone, error) {
	d, err := t.store.Get(droneID)
	if err != nil {
		return Drone{}, err
	}
	if d.Status == StatusFlying {
		return Drone{}, ErrNotGrounded
	}
	d.Status = StatusMaintenance
	d.UpdatedAt = time.Now().UTC()
	if err := t.store.Save(d); err != nil {
		return Drone{}, err
	}
	_ = t.journal.Append("drone", map[string]any{"event": "maintenance", "drone_id": droneID})
	return d, nil
}
