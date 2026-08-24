package route

import (
	"lineuav/internal/line"
	"lineuav/internal/tower"
)

// Planner builds inspection routes from the current line tower sequence.
type Planner struct {
	lines  *line.Store
	towers *tower.Store
	seq    *line.Sequence
	alt    *Altitude
}

// NewPlanner wires the planner to line, tower and altitude sources.
func NewPlanner(lines *line.Store, towers *tower.Store, seq *line.Sequence, alt *Altitude) *Planner {
	return &Planner{lines: lines, towers: towers, seq: seq, alt: alt}
}

// Plan creates a new route for the line using the current tower sequence and
// the live tower heights.
func (p *Planner) Plan(lineID string) (Route, error) {
	item, err := p.lines.Get(lineID)
	if err != nil {
		return Route{}, err
	}
	towerIDs, err := p.seq.Snapshot(lineID)
	if err != nil {
		return Route{}, err
	}
	planned := NewRoute(lineID, item.Version)
	for idx, towerID := range towerIDs {
		t, err := p.towers.Get(towerID)
		if err != nil {
			return Route{}, err
		}
		altitude, err := p.alt.For(towerID)
		if err != nil {
			return Route{}, err
		}
		wp := BuildWaypoint(t, idx, altitude)
		// Keep a small lateral offset from the tower axis while sweeping.
		wp.Lat, wp.Lng = tower.Offset(t.Lat, t.Lng, 6, 3)
		planned = planned.AddWaypoint(wp)
	}
	if len(planned.Waypoints) == 0 {
		return Route{}, ErrNoWaypoints
	}
	return planned, nil
}
