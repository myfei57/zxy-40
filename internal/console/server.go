package console

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"lineuav/internal/app"
)

// Server exposes the LineUAV console pages and JSON APIs.
type Server struct {
	app  *app.App
	root chi.Router
}

// NewServer wires every page and API route to the application services.
func NewServer(a *app.App) *Server {
	s := &Server{app: a}
	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)
	r.Use(s.requestLog)
	r.Get("/", s.handleIndex)
	r.Get("/tasks", s.handleTasksPage)
	r.Get("/routes", s.handleRoutesPage)
	r.Get("/media", s.handleMediaPage)
	r.Get("/defects", s.handleDefectsPage)
	r.Route("/api", func(api chi.Router) {
		api.Get("/health", s.handleHealth)
		api.Get("/namespaces", s.handleListNamespaces)
		api.Post("/namespaces", s.handleCreateNamespace)
		api.Get("/namespaces/{id}", s.handleGetNamespace)
		api.Get("/lines", s.handleListLines)
		api.Post("/lines", s.handleCreateLine)
		api.Get("/lines/{id}/sequence", s.handleLineSequence)
		api.Post("/lines/{id}/towers", s.handleAddTower)
		api.Delete("/lines/{id}/towers/{tower_id}", s.handleRemoveTower)
		api.Post("/lines/{id}/replan", s.handleReplanLine)
		api.Get("/towers", s.handleListTowers)
		api.Post("/towers", s.handleCreateTower)
		api.Post("/towers/{id}/height", s.handleUpdateHeight)
		api.Post("/towers/{id}/status", s.handleSetTowerStatus)
		api.Get("/routes", s.handleListRoutes)
		api.Post("/routes/plan", s.handlePlanRoute)
		api.Get("/routes/{id}", s.handleGetRoute)
		api.Get("/tasks", s.handleListTasks)
		api.Post("/tasks", s.handleCreateTask)
		api.Get("/tasks/{id}", s.handleGetTask)
		api.Post("/tasks/{id}/launch", s.handleLaunchTask)
		api.Post("/tasks/{id}/pause", s.handlePauseTask)
		api.Post("/tasks/{id}/resume", s.handleResumeTask)
		api.Post("/tasks/{id}/complete", s.handleCompleteTask)
		api.Post("/tasks/{id}/requeue", s.handleRequeueTask)
		api.Post("/tasks/{id}/media/verify", s.handleVerifyTaskMedia)
		api.Get("/media", s.handleListMedia)
		api.Post("/media/upload", s.handleUploadMedia)
		api.Post("/media/spool", s.handleSpoolMedia)
		api.Post("/media/{id}/ack", s.handleAckMedia)
		api.Get("/drones", s.handleListDrones)
		api.Post("/drones", s.handleCreateDrone)
		api.Post("/drones/{id}/telemetry", s.handleDroneTelemetry)
		api.Post("/drones/{id}/land", s.handleDroneLand)
		api.Post("/drones/{id}/abort", s.handleDroneAbort)
		api.Post("/drones/{id}/maintenance", s.handleDroneMaintenance)
		api.Get("/defects", s.handleListDefects)
		api.Post("/defects/detect", s.handleDetectDefect)
		api.Post("/defects/{id}/resolve", s.handleResolveDefect)
		api.Get("/audit", s.handleListAudit)
	})
	s.root = r
	return s
}

// Handler returns the root HTTP handler of the console.
func (s *Server) Handler() http.Handler { return s.root }

// ListenAndServe starts the console HTTP server.
func (s *Server) ListenAndServe(addr string) error {
	srv := &http.Server{Addr: addr, Handler: s.root, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}
