package drone

import (
	"time"

	"lineuav/internal/store"
)

// BatteryGate decides whether a drone may take off. Implementations live in
// other packages so launch ordering stays the drone's responsibility.
type BatteryGate interface {
	Allow(droneID string) (bool, string, error)
}

// Launcher performs the pre-flight gate and takeoff transition.
type Launcher struct {
	store   *Store
	journal *store.Journal
}

// NewLauncher returns a launcher bound to the drone store.
func NewLauncher(store *Store, journal *store.Journal) *Launcher {
	return &Launcher{store: store, journal: journal}
}

// Launch takes a drone off only after the battery gate allows it.
func (l *Launcher) Launch(droneID, taskID, routeID string, gate BatteryGate) (Drone, error) {
	d, err := l.store.Get(droneID)
	if err != nil {
		return Drone{}, err
	}
	allowed, _, err := gate.Allow(droneID)
	if err != nil {
		return Drone{}, err
	}
	if !allowed {
		return Drone{}, ErrLowBattery
	}
	d.Status = StatusFlying
	d.TaskID = taskID
	d.RouteID = routeID
	d.UpdatedAt = time.Now().UTC()
	if err := l.store.Save(d); err != nil {
		return Drone{}, err
	}
	_ = l.journal.Append("drone", map[string]any{
		"event": "launched", "drone_id": droneID, "task_id": taskID, "route_id": routeID,
	})
	return d, nil
}
