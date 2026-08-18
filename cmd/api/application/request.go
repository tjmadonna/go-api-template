package application

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strings"
)

// IsJSONRequest checks if the request has a Content-Type of application/json
func (app *Application) IsJSONRequest(r *http.Request) bool {
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		return false
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}

	return strings.EqualFold(mediaType, "application/json")
}

// ParseJSONRequest parses the JSON body of the request into the provided destination struct
func (app *Application) ParseJSONRequest(r *http.Request, dst any) error {
	if !app.IsJSONRequest(r) {
		return errors.New("request is not JSON")
	}
	return json.NewDecoder(r.Body).Decode(dst)
}
