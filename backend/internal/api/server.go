package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/tasktracker/backend/internal/service"
)

// NewRouter builds the HTTP router with middleware and all API routes.
func NewRouter(svc *service.Service, corsOrigin string) http.Handler {
	h := NewHandler(svc)
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{corsOrigin},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", healthCheck)

	r.Route("/api/v1", func(r chi.Router) {
		registerTaskRoutes(r, h)
		registerTagRoutes(r, h)
		registerAnalyticsRoutes(r, h)
		registerNotificationRoutes(r, h)
		registerViewRoutes(r, h)
	})

	return r
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func registerTaskRoutes(r chi.Router, h *Handler) {
	r.Get("/tasks", h.listTasks)
	r.Post("/tasks", h.createTask)
	r.Get("/tasks/{id}", h.getTask)
	r.Patch("/tasks/{id}", h.updateTask)
	r.Delete("/tasks/{id}", h.deleteTask)
	r.Patch("/tasks/{id}/reorder", h.reorderTask)
}

func registerTagRoutes(r chi.Router, h *Handler) {
	r.Get("/tags", h.listTags)
	r.Post("/tags", h.createTag)
	r.Patch("/tags/{id}", h.updateTag)
	r.Delete("/tags/{id}", h.deleteTag)
}

func registerAnalyticsRoutes(r chi.Router, h *Handler) {
	r.Get("/analytics/summary", h.analyticsSummary)
}

func registerNotificationRoutes(r chi.Router, h *Handler) {
	r.Get("/notifications", h.listNotifications)
	r.Get("/notifications/unread-count", h.unreadCount)
	r.Patch("/notifications/{id}/read", h.markNotificationRead)
	r.Post("/notifications/read-all", h.markAllRead)
}

func registerViewRoutes(r chi.Router, h *Handler) {
	r.Get("/views", h.listViews)
	r.Post("/views", h.createView)
	r.Patch("/views/{id}", h.updateView)
	r.Delete("/views/{id}", h.deleteView)
}
