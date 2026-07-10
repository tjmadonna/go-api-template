package main

import (
	"net/http"

	"github.com/tjmadonna/go-api-template/cmd/api/application"
)

// createRoutes creates the routes for the application
func createRoutes(app *application.Application) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", app.WrapStandardMiddleware(func(w http.ResponseWriter, r *http.Request) {
		app.WriteNotFoundResponse(w, r, "the requested resource was not found")
	}))

	return mux
}
