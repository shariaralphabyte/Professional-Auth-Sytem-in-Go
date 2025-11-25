package utils

import (
	"encoding/json"
	"net/http"
)

// JSONResponse sends a JSON response
func JSONResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// JSONError sends a JSON error response
func JSONError(w http.ResponseWriter, status int, message string) {
	JSONResponse(w, status, map[string]string{
		"error": message,
	})
}

// JSONErrorWithDetails sends a JSON error response with details
func JSONErrorWithDetails(w http.ResponseWriter, status int, message, details string) {
	JSONResponse(w, status, map[string]string{
		"error":   message,
		"details": details,
	})
}
