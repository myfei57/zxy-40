package verifycase

import (
	"testing"

	"lineuav/internal/app"
	"lineuav/internal/drone"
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

func TestLuLaunchAfterRouteDurable(t *testing.T) {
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
	d, err := a.CreateDrone("DJI-M300-01", 95)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := a.Creator.Create(item.ID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Routes.Delete(tk.RouteID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Launcher.Launch(tk.ID); err == nil {
		t.Fatal("launch must fail when the route file is not durable")
	}
	cur, err := a.Drones.Get(d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cur.Status != drone.StatusGrounded {
		t.Fatalf("drone must stay grounded, got %s", cur.Status)
	}
}
