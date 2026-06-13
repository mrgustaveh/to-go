package api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func getKey(r *http.Request) int {
	keyStr := chi.URLParam(r, "id")
	if keyStr == "" {
		return -1
	}
	key, err := strconv.Atoi(keyStr)
	if err != nil {
		return -1
	}
	return key
}
