package main

import (
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/mrgustaveh/to-go/internals/api"
	"github.com/mrgustaveh/to-go/store"
)

func main() {
	port := ":8081"
	router := chi.NewMux()
	store := store.NewStore()
	apiServer := api.New(port, router, store)

	fmt.Printf("Starting server at port %v....\n", port)
	err := apiServer.Start()
	if err != nil {
		panic("could not start server")
	}
}
