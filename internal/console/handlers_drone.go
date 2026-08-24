package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"lineuav/internal/drone"
)

func (s *Server) handleListDrones(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Drones.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	checks, err := s.app.BatteryHistory.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	type droneView struct {
		drone.Drone
		LastBattery int `json:"last_battery_percent"`
	}
	views := make([]droneView, 0, len(items))
	for _, d := range items {
		last, ok, lastErr := s.app.BatteryHistory.Last(d.ID)
		if lastErr != nil {
			writeError(w, http.StatusInternalServerError, lastErr)
			return
		}
		if !ok {
			last = d.BatteryPercent
		}
		views = append(views, droneView{Drone: d, LastBattery: last})
	}
	writeJSON(w, http.StatusOK, map[string]any{"drones": views, "battery_checks": checks})
}

func (s *Server) handleCreateDrone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		Battery int    `json:"battery"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	d, err := s.app.CreateDrone(req.Name, req.Battery)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) handleDroneTelemetry(w http.ResponseWriter, r *http.Request) {
	droneID := chi.URLParam(r, "id")
	var req struct {
		Battery int `json:"battery"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	d, err := s.app.Telemetry.UpdateBattery(droneID, req.Battery)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleDroneLand(w http.ResponseWriter, r *http.Request) {
	droneID := chi.URLParam(r, "id")
	d, err := s.app.Telemetry.Land(droneID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleDroneAbort(w http.ResponseWriter, r *http.Request) {
	droneID := chi.URLParam(r, "id")
	d, err := s.app.Telemetry.Abort(droneID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleDroneMaintenance(w http.ResponseWriter, r *http.Request) {
	droneID := chi.URLParam(r, "id")
	d, err := s.app.Telemetry.EnterMaintenance(droneID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}
