package api

import (
	"fmt"
	"net/http"
)

func (a *API) indexHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("visited the index route")
}
