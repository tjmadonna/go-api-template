package application

import (
	"encoding/json"
	"errors"
	"net/http"
)

// IsJSONRequest checks if the request has a Content-Type of application/json
func (app *Application) IsJSONRequest(r *http.Request) bool {
	return r.Header.Get("Content-Type") == "application/json"
}

// ParseJSONRequest parses the JSON body of the request into the provided destination struct
func (app *Application) ParseJSONRequest(r *http.Request, dst any) error {
	if !app.IsJSONRequest(r) {
		return errors.New("request is not JSON")
	}
	return json.NewDecoder(r.Body).Decode(dst)
}
