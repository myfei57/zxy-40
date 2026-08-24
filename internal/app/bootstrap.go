package app

import (
	"fmt"
	"os"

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

// New constructs the full application wiring over the given data root.
func New(root string) (*App, error) {
	if root == "" {
		root = "data"
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create data root: %w", err)
	}
	fs, err := store.NewFileStore(root)
	if err != nil {
		return nil, err
	}
	journal := store.NewJournal(fs)
	acks := store.NewAckStore(fs)
	a := &App{
		Root:           root,
		FS:             fs,
		Acks:           acks,
		Journal:        journal,
		Namespaces:     ns.NewRegistry(fs),
		Lines:          line.NewStore(fs),
		Towers:         tower.NewStore(fs),
		Routes:         route.NewStore(fs),
		Tasks:          task.NewStore(fs),
		Drones:         drone.NewStore(fs),
		Media:          media.NewStore(fs),
		Defects:        defect.NewStore(fs),
		Quotas:         quota.NewStore(fs),
		Audit:          audit.NewStore(journal),
		BatteryHistory: battery.NewHistory(fs),
	}
	a.Sequence = line.NewSequence(a.Lines)
	a.Adjuster = line.NewAdjuster(a.Lines, a.Towers)
	a.Height = tower.NewHeightService(a.Towers)
	a.Battery = battery.NewChecker(a.Drones, battery.DefaultPolicy(), a.BatteryHistory)
	a.Planner = route.NewPlanner(a.Lines, a.Towers, a.Sequence, route.NewAltitude(a.Towers))
	a.Rotation = media.NewRotation(a.Lines, a.Towers)
	a.Assigner = defect.NewAssigner(a.Lines, a.Towers)
	a.Deduper = defect.NewDeduper(a.Defects)
	a.QuotaService = quota.NewService(a.Quotas)
	a.Cursor = media.NewCursor(fs, acks)
	a.Uploader = media.NewUploader(a.Media, fs, a.QuotaService, a.Rotation, a.Cursor)
	a.Backlog = media.NewBacklog(a.Media, fs, acks, a.Rotation)
	a.Verifier = media.NewVerifier(a.Media)
	a.AckService = media.NewAckService(acks)
	a.Detector = defect.NewDetector(a.Defects, a.Media, a.Assigner, a.Deduper)
	a.DroneLauncher = drone.NewLauncher(a.Drones, journal)
	a.Telemetry = drone.NewTelemetry(a.Drones, journal)
	a.Creator = task.NewCreator(a.Lines, a.Tasks, a.Routes, a.Planner)
	a.Launcher = task.NewLauncher(a.Tasks, a.Routes, a.DroneLauncher, a.Battery, a.QuotaService, journal)
	a.Pauser = task.NewPauser(a.Tasks, journal)
	a.Resumer = task.NewResumer(a.Tasks, a.Lines, a.Backlog, a.Verifier, journal)
	a.Completer = task.NewCompleter(a.Tasks, a.Lines, a.Verifier, a.Audit, journal)
	a.Requeuer = task.NewRequeuer(a.Tasks, a.Defects, a.Deduper, journal)
	return a, nil
}
