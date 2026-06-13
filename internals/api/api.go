// Package api - will have the server definitions and the api handler
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type API struct {
	port   string
	router *chi.Mux
}

func New(port string, router *chi.Mux) *API {
	return &API{
		port:   port,
		router: router,
	}
}

func (a *API) Start() error {
	a.router.Route("/api/v1", func(r chi.Router) {
		r.Get("/", a.indexHandler)
	})

	return http.ListenAndServe(a.port, a.router)
}
