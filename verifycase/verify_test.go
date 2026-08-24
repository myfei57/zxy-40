package verifycase

import (
	"testing"

	"lineuav/internal/app"
	"lineuav/internal/task"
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

func TestLuTaskCompleteAfterMediaVerified(t *testing.T) {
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
	d, err := a.CreateDrone("DJI-M300-01", 95)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := a.Creator.Create(item.ID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Launcher.Launch(tk.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Uploader.Upload(tk.ID, item.ID, t1.ID, []byte{1, 2, 3}, 800, 600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Completer.Complete(tk.ID); err == nil {
		t.Fatal("task completion must fail while media is missing")
	}
	cur, err := a.Tasks.Get(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cur.Status == task.StatusCompleted {
		t.Fatal("task must not be completed without a verified media set")
	}
}
