package main

import (
	"net/http"

	"github.com/tjmadonna/go-api-template/cmd/api/application"
	"github.com/tjmadonna/go-api-template/cmd/api/handler"
)

// createRoutes creates the routes for the application
func createRoutes(app *application.Application) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/health", app.WrapStandardMiddleware(app.RequireMethod(http.MethodGet, handler.GetHealth(app))))

	mux.Handle("/", app.WrapStandardMiddleware(func(w http.ResponseWriter, r *http.Request) {
		app.WriteNotFoundResponse(w, r, "the requested resource was not found")
	}))

	return mux
}
