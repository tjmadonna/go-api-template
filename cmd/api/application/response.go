package application

import (
	"encoding/json"
	"maps"
	"net/http"
)

// ResponseData is a free-form payload for a successful response.
type ResponseData map[string]any

// errorBody carries a human-readable message and field-level error details
type errorBody struct {
	Details map[string][]string `json:"details,omitempty"`
	Message string              `json:"message"`
}

// successEnvelope is the standard shape for every successful JSON response:
type successEnvelope struct {
	Data    ResponseData `json:"data,omitempty"`
	Success bool         `json:"success"`
}

// errorEnvelope is the standard shape for every error JSON response:
type errorEnvelope struct {
	Error   errorBody `json:"error"`
	Success bool      `json:"success"`
}

// writeJSON marshals v and writes it as the response body with the given status.
func (app *Application) writeJSON(w http.ResponseWriter, status int, v any, headers http.Header) error {
	maps.Copy(w.Header(), headers)

	// Set security headers (adjust as needed)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)

	// json.Marshal produces compact JSON by default
	js, err := json.Marshal(v)
	if err != nil {
		return err
	}

	_, err = w.Write(js)
	return err
}

// writeErrorResponse sends a standard error envelope with status code, message, and optional field-level details.
func (app *Application) writeErrorResponse(w http.ResponseWriter, r *http.Request, status int, message string, details map[string][]string) {
	env := errorEnvelope{
		Success: false,
		Error: errorBody{
			Message: message,
			Details: details,
		},
	}

	if err := app.writeJSON(w, status, env, nil); err != nil {
		app.LogError(r, err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// writeSuccessJSON sends a standard success envelope with status code and data.
func (app *Application) writeSuccessJSON(w http.ResponseWriter, status int, data ResponseData, headers http.Header) error {
	return app.writeJSON(w, status, successEnvelope{Success: true, Data: data}, headers)
}

// WriteOKResponse sends a 200 OK response with the data
func (app *Application) WriteOKResponse(w http.ResponseWriter, r *http.Request, data ResponseData, headers http.Header) {
	if err := app.writeSuccessJSON(w, http.StatusOK, data, headers); err != nil {
		app.LogError(r, err)
	}
}

// WriteCreatedResponse sends a 201 Created response with the data
func (app *Application) WriteCreatedResponse(w http.ResponseWriter, r *http.Request, data ResponseData, headers http.Header) {
	if err := app.writeSuccessJSON(w, http.StatusCreated, data, headers); err != nil {
		app.LogError(r, err)
	}
}

// WriteAcceptedResponse sends a 202 Accepted response with the data
func (app *Application) WriteAcceptedResponse(w http.ResponseWriter, r *http.Request, data ResponseData, headers http.Header) {
	if err := app.writeSuccessJSON(w, http.StatusAccepted, data, headers); err != nil {
		app.LogError(r, err)
	}
}

// WriteBadRequestResponse sends a 400 Bad Request response with the error message
func (app *Application) WriteBadRequestResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.writeErrorResponse(w, r, http.StatusBadRequest, message, nil)
}

// WriteUnauthorizedResponse sends a 401 Unauthorized response with the error message
func (app *Application) WriteUnauthorizedResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.writeErrorResponse(w, r, http.StatusUnauthorized, message, nil)
}

// WriteForbiddenResponse sends a 403 Forbidden response with the error message
func (app *Application) WriteForbiddenResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.writeErrorResponse(w, r, http.StatusForbidden, message, nil)
}

// WriteNotFoundResponse sends a 404 Not Found response with the error message
func (app *Application) WriteNotFoundResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.writeErrorResponse(w, r, http.StatusNotFound, message, nil)
}

// WriteMethodNotAllowedResponse sends a 405 Method Not Allowed response with the error message
func (app *Application) WriteMethodNotAllowedResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.writeErrorResponse(w, r, http.StatusMethodNotAllowed, message, nil)
}

// WriteConflictResponse sends a 409 Conflict response with the error message
func (app *Application) WriteConflictResponse(w http.ResponseWriter, r *http.Request, message string) {
	app.writeErrorResponse(w, r, http.StatusConflict, message, nil)
}

// WriteUnprocessableEntityResponse sends a 422 Unprocessable Entity response with field-level validation errors,
// typically produced by ValidationErrors.
func (app *Application) WriteUnprocessableEntityResponse(w http.ResponseWriter, r *http.Request, errors map[string][]string) {
	app.writeErrorResponse(w, r, http.StatusUnprocessableEntity, "validation failed", errors)
}

// WriteInternalServerErrorResponse logs the error and sends a 500 Internal Server Error response
func (app *Application) WriteInternalServerErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.LogError(r, err)
	message := "The server encountered a problem and could not process your request"
	app.writeErrorResponse(w, r, http.StatusInternalServerError, message, nil)
}
