package route

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Waypoint is one planned stop of an inspection route.
type Waypoint struct {
	TowerID  string  `json:"tower_id"`
	Sequence int     `json:"sequence"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
	Altitude float64 `json:"altitude"`
}

// Route is a planned inspection sweep over a line version.
type Route struct {
	ID        string     `json:"id"`
	LineID    string     `json:"line_id"`
	Version   int        `json:"version"`
	Waypoints []Waypoint `json:"waypoints"`
	PlannedAt time.Time  `json:"planned_at"`
}

var (
	ErrNoWaypoints  = errors.New("route has no waypoints")
	ErrRouteMissing = errors.New("route is missing")
)

// NewRoute builds an empty route for a line version.
func NewRoute(lineID string, version int) Route {
	return Route{
		ID:        uuid.NewString(),
		LineID:    lineID,
		Version:   version,
		Waypoints: []Waypoint{},
		PlannedAt: time.Now().UTC(),
	}
}

// AddWaypoint appends a stop to the route.
func (r Route) AddWaypoint(w Waypoint) Route {
	r.Waypoints = append(r.Waypoints, w)
	return r
}
