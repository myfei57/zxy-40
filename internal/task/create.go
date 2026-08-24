package task

import (
	"lineuav/internal/line"
	"lineuav/internal/route"
)

// Creator plans a route and registers a pending inspection task.
type Creator struct {
	lines   *line.Store
	tasks   *TaskStore
	routes  *route.Store
	planner *route.Planner
}

// NewCreator wires the creator to line, route and task storage.
func NewCreator(lines *line.Store, tasks *TaskStore, routes *route.Store, planner *route.Planner) *Creator {
	return &Creator{lines: lines, tasks: tasks, routes: routes, planner: planner}
}

// Create plans the route for the line, persists it durably, and returns the task.
func (c *Creator) Create(lineID, droneID string) (Task, error) {
	if _, err := c.lines.Get(lineID); err != nil {
		return Task{}, err
	}
	planned, err := c.planner.Plan(lineID)
	if err != nil {
		return Task{}, err
	}
	if err := c.routes.Save(planned); err != nil {
		return Task{}, err
	}
	t := NewTask(lineID, droneID)
	t.RouteID = planned.ID
	if err := c.tasks.Save(t); err != nil {
		return Task{}, err
	}
	return t, nil
}
