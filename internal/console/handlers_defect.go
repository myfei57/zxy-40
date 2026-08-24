package console

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

var errMediaNotFound = errors.New("media ack not found")

func mediaNotFoundError() error { return errMediaNotFound }

func (s *Server) handleListDefects(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Defects.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"defects": items})
}

func (s *Server) handleDetectDefect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MediaID  string  `json:"media_id"`
		LineID   string  `json:"line_id"`
		Kind     string  `json:"kind"`
		Severity string  `json:"severity"`
		NX       float64 `json:"nx"`
		NY       float64 `json:"ny"`
		NW       float64 `json:"nw"`
		NH       float64 `json:"nh"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	d, created, err := s.app.Detector.Detect(req.MediaID, req.LineID, req.Kind, req.Severity, req.NX, req.NY, req.NW, req.NH)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	status := http.StatusCreated
	if !created {
		status = http.StatusOK
	}
	writeJSON(w, status, d)
}

func (s *Server) handleResolveDefect(w http.ResponseWriter, r *http.Request) {
	defectID := chi.URLParam(r, "id")
	d, err := s.app.Deduper.Resolve(defectID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}
