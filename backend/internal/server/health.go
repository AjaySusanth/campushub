package server

import (
	"net/http"
	"encoding/json"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status": "available",
	}
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err!=nil {
		http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
	}
}