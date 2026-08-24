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

func waypointTowers(r route.Route) []string {
	out := make([]string, 0, len(r.Waypoints))
	for _, wp := range r.Waypoints {
		out = append(out, wp.TowerID)
	}
	return out
}

func containsTower(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func TestLuRouteUsesCurrentTowerSeq(t *testing.T) {
	a := newTestApp(t)
	region, err := a.Namespaces.Create("华东网区", "华东")
	if err != nil {
		t.Fatal(err)
	}
	item, err := a.CreateLine(region.ID, "华东线-01")
	if err != nil {
		t.Fatal(err)
	}
	t1 := tower.NewTower(item.ID, "T-01", 31.2304, 121.4737, 35)
	if err := a.Towers.Save(t1); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Adjuster.AddTower(item.ID, t1.ID); err != nil {
		t.Fatal(err)
	}
	t2 := tower.NewTower(item.ID, "T-02", 31.2320, 121.4750, 42)
	if err := a.Towers.Save(t2); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Adjuster.AddTower(item.ID, t2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Planner.Plan(item.ID); err != nil {
		t.Fatal(err)
	}
	t3 := tower.NewTower(item.ID, "T-03", 31.2335, 121.4762, 38)
	if err := a.Towers.Save(t3); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Adjuster.AddTower(item.ID, t3.ID); err != nil {
		t.Fatal(err)
	}
	planned, err := a.Planner.Plan(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !containsTower(waypointTowers(planned), t3.ID) {
		t.Fatalf("new tower skipped from route: %v", waypointTowers(planned))
	}
}
