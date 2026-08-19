package handler

import (
	"net/http"

	"github.com/tjmadonna/go-api-template/cmd/api/application"
)

// GetHealth returns response if the application is healthy.
func GetHealth(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		app.WriteOKResponse(w, r, application.ResponseData{"status": "ok"}, nil)
	}
}
