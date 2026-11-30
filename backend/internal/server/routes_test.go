package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutes(t *testing.T) {
	router := RegisterRoutes(nil)
	tests := []struct {
		name           string
		method         string
		target         string
		expectedStatus int
	}{
		{
			name:           "GET /health returns 200",
			method:         http.MethodGet,
			target:         "/health",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "POST /health returns 405 Method Not Allowed",
			method:         http.MethodPost,
			target:         "/health",
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "GET /nonexistent returns 404 Not Found",
			method:         http.MethodGet,
			target:         "/nonexistent",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, nil)
			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)
			if rr.Code != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, rr.Code)
			}

			if tc.target == "/health" && tc.method == http.MethodGet {
				var body map[string]string
				if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
					t.Fatalf("failed to decode JSON: %v", err)
				}
				if body["status"] != "available" {
					t.Errorf("expected status %q, got %q", "available", body["status"])
				}
			}
		})
	}

}
