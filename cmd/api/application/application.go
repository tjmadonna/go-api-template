package application

import (
	"log/slog"
	"net/http"
)

// Application holds the application-wide parameters
type Application struct {
	Logger *slog.Logger
}

// LogError logs an error message to the application logger
func (app *Application) LogError(r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)
	app.Logger.Error(err.Error(), "method", method, "uri", uri)
}
