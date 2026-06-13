// Package api - will have the server definitions and the api handler
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mrgustaveh/to-go/store"
)

type API struct {
	port   string
	router *chi.Mux
	store  *store.Store
}

func New(port string, router *chi.Mux, store *store.Store) *API {
	return &API{
		port:   port,
		router: router,
		store:  store,
	}
}

func (a *API) Start() error {
	a.router.Use(middleware.Logger)
	a.router.Route("/api/v1", func(r chi.Router) {
		r.Get("/todos/", a.getAllTodosHandler)
		r.Post("/todos/", a.createTodoHandler)
		r.Patch("/todos/{id}/", a.updatedTodoHandler)
		r.Delete("/todos/{id}/", a.deleteTodoHandler)
	})

	return http.ListenAndServe(a.port, a.router)
}
