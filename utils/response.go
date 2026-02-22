package utils

import (
	"encoding/json"
	"net/http"
)

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-type", "application/json")

	w.WriteHeader(status)

	// 	Why Use json.NewEncoder(w).Encode(data) Instead of json.Marshal(data)?
	// - json.Marshal(data) returns a byte slice, which you then need to write manually with w.Write.
	// - json.NewEncoder(w).Encode(data) skips that step: it directly streams JSON to the response writer.
	// - It’s more efficient for large data, since it avoids creating an intermediate byte slice in memory.

	//  In short:
	// json.NewEncoder(w).Encode(data) means “take data, convert it to JSON, and write it directly into the HTTP response body.”

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func Error(w http.ResponseWriter, message string, status int) {
	JSON(w, status, map[string]string{
		"error": message,
	})
}
