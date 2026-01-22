package apihttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-openapi/runtime/middleware"
)

func NewRouter() http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Logger)

	r.Get("/openapi.yaml", OpenAPIHandler)

	swagger := middleware.SwaggerUI(middleware.SwaggerUIOpts{
		Path:    "/docs",
		SpecURL: "/openapi.yaml",
	}, nil)
	r.Handle("/docs", swagger)
	r.Handle("/docs/*", swagger)

	r.Get("/health", Health)
	r.Route("/users", func(r chi.Router) {
		r.Get("/", ListUsers)
		r.Post("/", CreateUser)
		r.Get("/{id}", GetUser)
	})

	return r
}
