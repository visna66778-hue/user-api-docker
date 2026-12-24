package routes

import (
	"net/http"

	"user-api/internal/handlers"
)

// Register attaches all API endpoints to mux.
func Register(mux *http.ServeMux, api *handlers.API) {
	mux.HandleFunc("POST /adduser", api.AddUser)
	mux.HandleFunc("GET /user/{uid}", api.GetUser)
	mux.HandleFunc("GET /activate/{uid}", api.Activate)
	mux.HandleFunc("GET /slow", api.Slow)
	mux.HandleFunc("GET /wrong", api.Wrong)
}
