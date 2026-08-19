package application

import (
	"errors"
	"net/http"
)

// WrapStandardMiddleware wraps the standard middleware around a handler
func (app *Application) WrapStandardMiddleware(h http.HandlerFunc) http.Handler {
	m := app.LogRequest(h)
	m = app.RecoverPanic(m)
	return m
}

// RequireMethod rejects requests using a different HTTP method than the one allowed.
func (app *Application) RequireMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			app.WriteMethodNotAllowedResponse(w, r, "method not allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LogRequest logs the request information to the application logger
func (app *Application) LogRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var (
			ip     = r.RemoteAddr
			proto  = r.Proto
			method = r.Method
			uri    = r.URL.RequestURI()
		)
		app.Logger.Info("received request", "ip", ip, "proto", proto, "method", method, "uri", uri)
		next.ServeHTTP(w, r)
	})
}

// RecoverPanic recovers from panics and writes an internal server error response
func (app *Application) RecoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Connection", "close")
				app.WriteInternalServerErrorResponse(w, r, errors.New("internal server error"))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
