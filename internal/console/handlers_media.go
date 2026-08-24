package console

import (
	"encoding/base64"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleListMedia(w http.ResponseWriter, r *http.Request) {
	taskID := r.URL.Query().Get("task_id")
	var items []any
	var err error
	if taskID != "" {
		records, listErr := s.app.Media.ListByTask(taskID)
		err = listErr
		cursor, cursorErr := s.app.Cursor.Position(taskID)
		if cursorErr != nil {
			err = cursorErr
		}
		for _, m := range records {
			items = append(items, map[string]any{
				"media": m, "ack_durable": s.app.AckService.Durable(m.ID), "cursor": cursor,
			})
		}
	} else {
		records, listErr := s.app.Media.List()
		err = listErr
		for _, m := range records {
			items = append(items, map[string]any{
				"media": m, "ack_durable": s.app.AckService.Durable(m.ID),
			})
		}
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	integrity := map[string]any{}
	if taskID != "" {
		t, getErr := s.app.Tasks.Get(taskID)
		if getErr != nil {
			writeError(w, http.StatusInternalServerError, getErr)
			return
		}
		item, lineErr := s.app.Lines.Get(t.LineID)
		if lineErr != nil {
			writeError(w, http.StatusInternalServerError, lineErr)
			return
		}
		total, verified, missing, integrityErr := s.app.Verifier.Integrity(taskID, item.TowerIDs)
		if integrityErr != nil {
			writeError(w, http.StatusInternalServerError, integrityErr)
			return
		}
		integrity = map[string]any{"total": total, "verified": verified, "missing_towers": missing}
	}
	writeJSON(w, http.StatusOK, map[string]any{"media": items, "integrity": integrity})
}

func (s *Server) handleUploadMedia(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TaskID  string `json:"task_id"`
		LineID  string `json:"line_id"`
		TowerID string `json:"tower_id"`
		Image   string `json:"image"`
		Width   int    `json:"width"`
		Height  int    `json:"height"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	image, err := base64.StdEncoding.DecodeString(req.Image)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	m, err := s.app.Uploader.Upload(req.TaskID, req.LineID, req.TowerID, image, req.Width, req.Height)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) handleSpoolMedia(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TaskID  string `json:"task_id"`
		TowerID string `json:"tower_id"`
		Image   string `json:"image"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	image, err := base64.StdEncoding.DecodeString(req.Image)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.app.Backlog.Spool(req.TaskID, req.TowerID, image); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"task_id": req.TaskID, "tower_id": req.TowerID, "spooled": true})
}

func (s *Server) handleAckMedia(w http.ResponseWriter, r *http.Request) {
	mediaID := chi.URLParam(r, "id")
	rec, ok, err := s.app.AckService.Confirm(mediaID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, mediaNotFoundError())
		return
	}
	writeJSON(w, http.StatusOK, rec)
}
