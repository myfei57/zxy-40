package app

import (
	"lineuav/internal/drone"
	"lineuav/internal/line"
	"lineuav/internal/media"
	"lineuav/internal/tower"
)

// SeedDemo creates a demo network, line, towers, drone, route and media when
// the data root is empty, so the console opens with inspectable content.
func (a *App) SeedDemo() error {
	count, err := a.Namespaces.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	region, err := a.Namespaces.Create("华东网区", "华东")
	if err != nil {
		return err
	}
	item := line.NewLine(region.ID, "华东线-01")
	if err := a.Lines.Save(item); err != nil {
		return err
	}
	towers := []tower.Tower{
		tower.NewTower(item.ID, "T-01", 31.2304, 121.4737, 35),
		tower.NewTower(item.ID, "T-02", 31.2320, 121.4750, 42),
		tower.NewTower(item.ID, "T-03", 31.2335, 121.4762, 38),
	}
	for _, t := range towers {
		if err := a.Towers.Save(t); err != nil {
			return err
		}
		if _, err := a.Adjuster.AddTower(item.ID, t.ID); err != nil {
			return err
		}
	}
	d := drone.NewDrone("DJI-M300-01", 95)
	if err := a.Drones.Save(d); err != nil {
		return err
	}
	tk, err := a.Creator.Create(item.ID, d.ID)
	if err != nil {
		return err
	}
	if _, err := a.Launcher.Launch(tk.ID); err != nil {
		return err
	}
	image := make([]byte, 1024)
	for i := range image {
		image[i] = byte(i % 251)
	}
	var first media.Media
	for _, t := range towers {
		rec, err := a.Uploader.Upload(tk.ID, item.ID, t.ID, image, 1280, 720)
		if err != nil {
			return err
		}
		if first.ID == "" {
			first = rec
		}
	}
	if _, _, err := a.Detector.Detect(first.ID, item.ID, "insulator", "medium", 0.4, 0.4, 0.2, 0.2); err != nil {
		return err
	}
	if err := a.Verifier.MarkAll(tk.ID); err != nil {
		return err
	}
	if _, err := a.Completer.Complete(tk.ID); err != nil {
		return err
	}
	return a.Audit.RecordTask(tk.ID, "demo_seed", "demo network seeded")
}
