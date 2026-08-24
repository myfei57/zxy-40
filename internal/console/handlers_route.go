package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handlePlanRoute(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LineID string `json:"line_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	planned, err := s.app.ReplanLine(req.LineID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, planned)
}

func (s *Server) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Routes.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"routes": items})
}

func (s *Server) handleGetRoute(w http.ResponseWriter, r *http.Request) {
	routeID := chi.URLParam(r, "id")
	item, err := s.app.Routes.Get(routeID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
