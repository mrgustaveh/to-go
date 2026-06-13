package main

import (
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/mrgustaveh/to-go/internals/api"
)

func main() {
	port := ":8081"
	router := chi.NewMux()
	apiServer := api.New(port, router)

	fmt.Printf("Starting server at port %v....\n", port)
	err := apiServer.Start()
	if err != nil {
		panic("could not start server")
	}
}
