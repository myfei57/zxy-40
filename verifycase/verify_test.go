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

func TestLuDefectRegionMappingCorrect(t *testing.T) {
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
	if _, err := a.Launcher.Launch(tk.ID); err != nil {
		t.Fatal(err)
	}
	m, err := a.Uploader.Upload(tk.ID, item.ID, t1.ID, []byte{5, 6, 7}, 1000, 1000)
	if err != nil {
		t.Fatal(err)
	}
	def, _, err := a.Detector.Detect(m.ID, item.ID, "insulator", "medium", 0.4, 0.4, 0.2, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	want := defect.Box{Left: 420, Top: 420, Right: 580, Bottom: 580}
	if def.Box != want {
		t.Fatalf("mapped box %+v, want %+v", def.Box, want)
	}
}
