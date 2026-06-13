package api

import (
	"encoding/json"
	"net/http"

	"github.com/mrgustaveh/to-go/store"
)

func (s *API) getAllTodosHandler(w http.ResponseWriter, r *http.Request) {
	todos := s.store.GetAllTodo()

	err := json.NewEncoder(w).Encode(todos)
	if err != nil {
		http.Error(w, "could not fetch todos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
}

type CreateTodoReq struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (s *API) createTodoHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoReq

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	s.store.CreateTodo(store.Todo{
		Title:       req.Title,
		Description: req.Description,
	})

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
}

type UpdateTodoReq struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (s *API) updatedTodoHandler(w http.ResponseWriter, r *http.Request) {
	key := getKey(r)
	if key == -1 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	var req UpdateTodoReq
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	err = s.store.Update(key, req.Title, req.Description)
	if err != nil {
		http.Error(w, "could not update todo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
}

func (s *API) deleteTodoHandler(w http.ResponseWriter, r *http.Request) {
	key := getKey(r)
	if key == -1 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	s.store.DeleteTodo(key)
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
}
