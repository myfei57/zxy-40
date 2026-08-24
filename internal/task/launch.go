package task

import (
	"time"

	"lineuav/internal/drone"
	"lineuav/internal/quota"
	"lineuav/internal/route"
	"lineuav/internal/store"
)

// Launcher gates launch on route durability and the battery pre-flight check.
type Launcher struct {
	tasks   *TaskStore
	routes  *route.Store
	launch  *drone.Launcher
	gate    drone.BatteryGate
	quota   *quota.Service
	journal *store.Journal
}

// NewLauncher wires launch to route durability, drone takeoff and quota.
func NewLauncher(tasks *TaskStore, routes *route.Store, launch *drone.Launcher, gate drone.BatteryGate, quota *quota.Service, journal *store.Journal) *Launcher {
	return &Launcher{tasks: tasks, routes: routes, launch: launch, gate: gate, quota: quota, journal: journal}
}

// Launch takes the task off only after its route is durable and the drone
// passes the pre-flight battery gate.
func (l *Launcher) Launch(taskID string) (Task, error) {
	t, err := l.tasks.Get(taskID)
	if err != nil {
		return Task{}, err
	}
	if err := t.Transition(StatusLaunched); err != nil {
		return Task{}, err
	}
	// Gate on the route file actually being on disk, not just registered in
	// memory: the route Save marks the id "registered" before the write
	// completes, so an in-flight or failed write would otherwise let a task
	// take off with no route file for the drone to fly.
	if !l.routes.Durable(t.RouteID) {
		return Task{}, ErrRouteNotDurable
	}
	if _, err := l.quota.Init(taskID, 200); err != nil {
		return Task{}, err
	}
	if _, err := l.launch.Launch(t.DroneID, taskID, t.RouteID, l.gate); err != nil {
		return Task{}, err
	}
	now := time.Now().UTC()
	t.LaunchedAt = &now
	t.Status = StatusLaunched
	if err := t.Transition(StatusExecuting); err != nil {
		return Task{}, err
	}
	t.Status = StatusExecuting
	if err := l.tasks.Save(t); err != nil {
		return Task{}, err
	}
	_ = l.journal.Append("task", map[string]any{"event": "launched", "task_id": taskID})
	return t, nil
}
