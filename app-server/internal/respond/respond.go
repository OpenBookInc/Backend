// Package respond provides helpers for writing JSON HTTP responses.
package respond

import (
	"encoding/json"
	"net/http"
)

// JSON writes v as a JSON response with status 200 and Content-Type application/json.
func JSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// Error writes a JSON {"error": "..."} response with the given status code.
// The message is properly JSON-encoded, so quotes and special characters are safe.
func Error(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
