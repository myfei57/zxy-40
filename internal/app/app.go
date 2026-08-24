package app

import (
	"errors"
	"fmt"

	"lineuav/internal/audit"
	"lineuav/internal/battery"
	"lineuav/internal/defect"
	"lineuav/internal/drone"
	"lineuav/internal/line"
	"lineuav/internal/media"
	"lineuav/internal/ns"
	"lineuav/internal/quota"
	"lineuav/internal/route"
	"lineuav/internal/store"
	"lineuav/internal/task"
	"lineuav/internal/tower"
)

// App wires every domain service of the LineUAV platform to one data root.
type App struct {
	Root           string
	FS             *store.FileStore
	Acks           *store.AckStore
	Journal        *store.Journal
	Namespaces     *ns.Registry
	Lines          *line.Store
	Towers         *tower.Store
	Routes         *route.Store
	Tasks          *task.TaskStore
	Drones         *drone.Store
	Media          *media.Store
	Defects        *defect.Store
	Quotas         *quota.Store
	Audit          *audit.Store
	BatteryHistory *battery.History
	Battery        *battery.Checker
	Sequence       *line.Sequence
	Adjuster       *line.Adjuster
	Height         *tower.HeightService
	Planner        *route.Planner
	Rotation       *media.Rotation
	Assigner       *defect.Assigner
	Deduper        *defect.Deduper
	Detector       *defect.Detector
	Uploader       *media.Uploader
	Backlog        *media.Backlog
	Verifier       *media.Verifier
	AckService     *media.AckService
	Cursor         *media.Cursor
	Creator        *task.Creator
	Launcher       *task.Launcher
	Pauser         *task.Pauser
	Resumer        *task.Resumer
	Completer      *task.Completer
	Requeuer       *task.Requeuer
	DroneLauncher  *drone.Launcher
	Telemetry      *drone.Telemetry
	QuotaService   *quota.Service
}

var (
	ErrNamespaceMissing = errors.New("namespace is missing")
	ErrNoLines          = errors.New("line has no towers")
)

// CreateLine registers a line inside an existing namespace.
func (a *App) CreateLine(namespaceID, name string) (line.Line, error) {
	if !a.Namespaces.Exists(namespaceID) {
		return line.Line{}, ErrNamespaceMissing
	}
	item := line.NewLine(namespaceID, name)
	if err := item.Valid(); err != nil {
		return line.Line{}, err
	}
	if err := a.Lines.Save(item); err != nil {
		return line.Line{}, err
	}
	return item, nil
}

// CreateTower registers a tower on a line and appends it to the sequence.
func (a *App) CreateTower(lineID, name string, lat, lng, height float64) (tower.Tower, error) {
	if !a.Lines.Exists(lineID) {
		return tower.Tower{}, line.ErrNotFound
	}
	t := tower.NewTower(lineID, name, lat, lng, height)
	if err := t.Valid(); err != nil {
		return tower.Tower{}, err
	}
	if err := a.Towers.Save(t); err != nil {
		return tower.Tower{}, err
	}
	if _, err := a.Adjuster.AddTower(lineID, t.ID); err != nil {
		return tower.Tower{}, err
	}
	return t, nil
}

// ReplanLine plans a fresh route for the line and retires the previous one.
func (a *App) ReplanLine(lineID string) (route.Route, error) {
	planned, err := a.Planner.Plan(lineID)
	if err != nil {
		return route.Route{}, err
	}
	all, err := a.Routes.List()
	if err != nil {
		return route.Route{}, err
	}
	for _, r := range all {
		if r.LineID == lineID {
			if err := a.Routes.Delete(r.ID); err != nil {
				return route.Route{}, err
			}
		}
	}
	if err := a.Routes.Save(planned); err != nil {
		return route.Route{}, err
	}
	return planned, nil
}

// VerifyTaskMedia marks every uploaded image of the task as quality-verified.
func (a *App) VerifyTaskMedia(taskID string) error {
	return a.Verifier.MarkAll(taskID)
}

// CreateDrone registers a grounded drone with an initial battery level.
func (a *App) CreateDrone(name string, batteryPercent int) (drone.Drone, error) {
	d := drone.NewDrone(name, batteryPercent)
	if err := d.Valid(); err != nil {
		return drone.Drone{}, err
	}
	if err := a.Drones.Save(d); err != nil {
		return drone.Drone{}, err
	}
	return d, nil
}

// UpdateTowerStatus changes the inspection state of a tower.
func (a *App) UpdateTowerStatus(towerID, status string) (tower.Tower, error) {
	if status != tower.StatusNormal && status != tower.StatusMaintenance {
		return tower.Tower{}, fmt.Errorf("unknown tower status %q", status)
	}
	t, err := a.Towers.Get(towerID)
	if err != nil {
		return tower.Tower{}, err
	}
	t.Status = status
	if err := a.Towers.Save(t); err != nil {
		return tower.Tower{}, err
	}
	return t, nil
}

// LineLength returns the total inspection length of a line in kilometers.
func (a *App) LineLength(lineID string) (float64, error) {
	item, err := a.Lines.Get(lineID)
	if err != nil {
		return 0, err
	}
	if len(item.TowerIDs) < 2 {
		return 0, ErrNoLines
	}
	total := 0.0
	prev, err := a.Towers.Get(item.TowerIDs[0])
	if err != nil {
		return 0, fmt.Errorf("tower: %w", err)
	}
	for _, id := range item.TowerIDs[1:] {
		next, err := a.Towers.Get(id)
		if err != nil {
			return 0, err
		}
		total += tower.Distance(prev, next)
		prev = next
	}
	return total / 1000.0, nil
}
