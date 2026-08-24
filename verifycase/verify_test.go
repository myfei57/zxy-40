package verifycase

import (
	"testing"

	"lineuav/internal/app"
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

func TestLuMediaRotationTowerCorrect(t *testing.T) {
	a := newTestApp(t)
	region, err := a.Namespaces.Create("华东网区", "华东")
	if err != nil {
		t.Fatal(err)
	}
	item, err := a.CreateLine(region.ID, "华东线-01")
	if err != nil {
		t.Fatal(err)
	}
	towers := []tower.Tower{
		tower.NewTower(item.ID, "T-01", 31.2304, 121.4737, 35),
		tower.NewTower(item.ID, "T-02", 31.2320, 121.4750, 42),
		tower.NewTower(item.ID, "T-03", 31.2335, 121.4762, 38),
	}
	for _, tw := range towers {
		if err := a.Towers.Save(tw); err != nil {
			t.Fatal(err)
		}
		if _, err := a.Adjuster.AddTower(item.ID, tw.ID); err != nil {
			t.Fatal(err)
		}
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
	m, err := a.Uploader.Upload(tk.ID, item.ID, towers[1].ID, []byte{1, 2, 3, 4}, 800, 600)
	if err != nil {
		t.Fatal(err)
	}
	def, _, err := a.Detector.Detect(m.ID, item.ID, "insulator", "medium", 0.4, 0.4, 0.2, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	if def.TowerID != towers[1].ID {
		t.Fatalf("defect attributed to tower %s, want %s", def.TowerID, towers[1].ID)
	}
}
