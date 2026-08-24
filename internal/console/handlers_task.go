package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Tasks.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LineID  string `json:"line_id"`
		DroneID string `json:"drone_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	t, err := s.app.Creator.Create(req.LineID, req.DroneID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	t, err := s.app.Tasks.Get(taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	remaining, err := s.app.QuotaService.Remaining(taskID)
	if err != nil {
		remaining = 0
	}
	writeJSON(w, http.StatusOK, map[string]any{"task": t, "quota_remaining": remaining})
}

func (s *Server) handleLaunchTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	t, err := s.app.Launcher.Launch(taskID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handlePauseTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	t, err := s.app.Pauser.Pause(taskID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleResumeTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	t, err := s.app.Resumer.Resume(taskID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleCompleteTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	t, err := s.app.Completer.Complete(taskID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleRequeueTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	var req struct {
		TowerID string `json:"tower_id"`
		Kind    string `json:"kind"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	d, err := s.app.Requeuer.Requeue(taskID, req.TowerID, req.Kind)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	count, err := s.app.Defects.CountByTower(taskID, req.TowerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"defect": d, "tower_defects": count})
}

func (s *Server) handleVerifyTaskMedia(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	if err := s.app.VerifyTaskMedia(taskID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"task_id": taskID, "verified": true})
}
