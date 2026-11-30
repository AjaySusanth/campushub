package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	handler := HealthHandler(nil)
	handler(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	// 5. Assert Content-Type Header
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("expected Content-Type %q, got %q", expectedContentType, contentType)
	}

	var body map[string]string

	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("failed to parse response body as JSON: %v", err)
	}

	if body["status"] != "available" {
		t.Errorf("expected status %q, got %q", "available", body["status"])
	}
}
