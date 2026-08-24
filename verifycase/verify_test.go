package verifycase

import (
	"testing"

	"lineuav/internal/app"
	"lineuav/internal/route"
	"lineuav/internal/tower"
)

func newTestApp(t *testing.T) *app.App {
	t.Helper()
	a, err := app.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func altitudeOf(r route.Route, towerID string) float64 {
	for _, wp := range r.Waypoints {
		if wp.TowerID == towerID {
			return wp.Altitude
		}
	}
	return -1
}

func TestLuRouteAltitudeFollowsTower(t *testing.T) {
	a := newTestApp(t)
	region, err := a.Namespaces.Create("华东网区", "华东")
	if err != nil {
		t.Fatal(err)
	}
	item, err := a.CreateLine(region.ID, "华东线-01")
	if err != nil {
		t.Fatal(err)
	}
	t1 := tower.NewTower(item.ID, "T-01", 31.2304, 121.4737, 30)
	if err := a.Towers.Save(t1); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Adjuster.AddTower(item.ID, t1.ID); err != nil {
		t.Fatal(err)
	}
	first, err := a.Planner.Plan(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := altitudeOf(first, t1.ID); got != 50 {
		t.Fatalf("initial altitude %v, want 50", got)
	}
	if _, err := a.Height.Update(t1.ID, 60); err != nil {
		t.Fatal(err)
	}
	second, err := a.Planner.Plan(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := altitudeOf(second, t1.ID); got != 80 {
		t.Fatalf("altitude after height update %v, want 80", got)
	}
}
