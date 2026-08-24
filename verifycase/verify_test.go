package verifycase

import (
	"testing"

	"lineuav/internal/app"
	"lineuav/internal/defect"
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

func TestLuDefectNoDuplicateOnRequeue(t *testing.T) {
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
	m, err := a.Uploader.Upload(tk.ID, item.ID, t1.ID, []byte{7, 8, 9}, 640, 480)
	if err != nil {
		t.Fatal(err)
	}
	if _, created, err := a.Detector.Detect(m.ID, item.ID, "insulator", "medium", 0.4, 0.4, 0.2, 0.2); err != nil || !created {
		t.Fatalf("first detection failed: created=%v err=%v", created, err)
	}
	if _, err := a.Requeuer.Requeue(tk.ID, t1.ID, "insulator"); err != nil {
		t.Fatal(err)
	}
	open := 0
	defects, err := a.Defects.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range defects {
		if d.TaskID == tk.ID && d.TowerID == t1.ID && d.Kind == "insulator" && d.Status == defect.StatusOpen {
			open++
		}
	}
	if open != 1 {
		t.Fatalf("expected one open defect after requeue, got %d", open)
	}
}
