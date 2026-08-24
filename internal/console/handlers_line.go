package console

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lineuav/internal/app"
)

func (s *Server) handleListNamespaces(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Namespaces.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"namespaces": items})
}

func (s *Server) handleCreateNamespace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string `json:"name"`
		Region string `json:"region"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.app.Namespaces.Create(req.Name, req.Region)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleGetNamespace(w http.ResponseWriter, r *http.Request) {
	namespaceID := chi.URLParam(r, "id")
	item, err := s.app.Namespaces.Get(namespaceID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleListLines(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Lines.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": items})
}

func (s *Server) handleCreateLine(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NamespaceID string `json:"namespace_id"`
		Name        string `json:"name"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.app.CreateLine(req.NamespaceID, req.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleLineSequence(w http.ResponseWriter, r *http.Request) {
	lineID := chi.URLParam(r, "id")
	item, err := s.app.Lines.Get(lineID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	towers, err := s.app.Towers.ListByLine(lineID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	heights, err := s.app.Height.Snapshot(lineID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	length, err := s.app.LineLength(lineID)
	if err != nil && !errors.Is(err, app.ErrNoLines) {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	seqVersion, err := s.app.Sequence.Version(lineID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"line": item, "towers": towers, "heights": heights, "length_km": length, "sequence_version": seqVersion,
	})
}

func (s *Server) handleAddTower(w http.ResponseWriter, r *http.Request) {
	lineID := chi.URLParam(r, "id")
	var req struct {
		TowerID string `json:"tower_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.app.Adjuster.AddTower(lineID, req.TowerID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleRemoveTower(w http.ResponseWriter, r *http.Request) {
	lineID := chi.URLParam(r, "id")
	towerID := chi.URLParam(r, "tower_id")
	item, err := s.app.Adjuster.RemoveTower(lineID, towerID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleReplanLine(w http.ResponseWriter, r *http.Request) {
	lineID := chi.URLParam(r, "id")
	planned, err := s.app.ReplanLine(lineID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, planned)
}

func (s *Server) handleListTowers(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Towers.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"towers": items})
}

func (s *Server) handleCreateTower(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LineID string  `json:"line_id"`
		Name   string  `json:"name"`
		Lat    float64 `json:"lat"`
		Lng    float64 `json:"lng"`
		Height float64 `json:"height"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	t, err := s.app.CreateTower(req.LineID, req.Name, req.Lat, req.Lng, req.Height)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) handleUpdateHeight(w http.ResponseWriter, r *http.Request) {
	towerID := chi.URLParam(r, "id")
	var req struct {
		Height float64 `json:"height"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	t, err := s.app.Height.Update(towerID, req.Height)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleSetTowerStatus(w http.ResponseWriter, r *http.Request) {
	towerID := chi.URLParam(r, "id")
	var req struct {
		Status string `json:"status"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	t, err := s.app.UpdateTowerStatus(towerID, req.Status)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}
