package router

import (
	"log/slog"

	_ "github.com/Krchnk/EM_go/docs" // swagger docs
	"github.com/Krchnk/EM_go/internal/handler"
	"github.com/Krchnk/EM_go/internal/middleware"
	"github.com/Krchnk/EM_go/internal/repository"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// New builds and returns the main application router.
func New(repo *repository.SubscriptionRepository, log *slog.Logger) *chi.Mux {
	h := handler.New(repo, log)

	r := chi.NewRouter()

	// global middleware
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)
	r.Use(middleware.Logger(log))

	// Swagger UI
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// API v1
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/subscriptions", func(r chi.Router) {
			// cost route must be before /{id} to avoid ambiguity
			r.Get("/cost", h.TotalCost)

			r.Post("/", h.Create)
			r.Get("/", h.List)

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", h.GetByID)
				r.Put("/", h.Update)
				r.Delete("/", h.Delete)
			})
		})
	})

	return r
}
