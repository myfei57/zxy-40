package route

import "lineuav/internal/tower"

// BuildWaypoint turns a tower into a route waypoint at the given altitude.
func BuildWaypoint(t tower.Tower, seq int, altitude float64) Waypoint {
	return Waypoint{
		TowerID:  t.ID,
		Sequence: seq,
		Lat:      t.Lat,
		Lng:      t.Lng,
		Altitude: altitude,
	}
}

// WaypointCount returns the number of planned stops.
func WaypointCount(r Route) int { return len(r.Waypoints) }
