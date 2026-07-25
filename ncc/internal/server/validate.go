package server

import (
	"net/http"
	"strings"
)

func ValidateRequired(w http.ResponseWriter, r *http.Request, fields map[string]string) bool {
	var missing []string
	for field, value := range fields {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, field)
		}
	}
	if len(missing) > 0 {
		respond(w, 400, map[string]interface{}{
			"error":  "validation failed",
			"fields": missing,
		})
		return false
	}
	return true
}

func ValidateBodyLimit(w http.ResponseWriter, r *http.Request) bool {
	if r.ContentLength > 10<<20 {
		respond(w, 413, map[string]string{"error": "request body too large (max 10MB)"})
		return false
	}
	return true
}
