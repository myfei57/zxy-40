package console

import "net/http"

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Audit.Recent(200)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": items})
}
