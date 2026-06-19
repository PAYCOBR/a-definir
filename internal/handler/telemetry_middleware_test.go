package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetIP(t *testing.T) {
	tests := []struct {
		name           string
		headers        map[string]string
		remoteAddr     string
		expected       string
	}{
		{
			name: "X-Forwarded-For single IP",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.1",
			},
			remoteAddr: "192.168.0.1:8080",
			expected:   "203.0.113.1",
		},
		{
			name: "X-Forwarded-For multiple IPs",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.5, 198.51.100.2",
			},
			remoteAddr: "192.168.0.1:8080",
			expected:   "203.0.113.5",
		},
		{
			name: "X-Real-IP overrides RemoteAddr",
			headers: map[string]string{
				"X-Real-IP": "198.51.100.10",
			},
			remoteAddr: "192.168.0.1:8080",
			expected:   "198.51.100.10",
		},
		{
			name: "X-Forwarded-For overrides X-Real-IP",
			headers: map[string]string{
				"X-Forwarded-For": "203.0.113.1",
				"X-Real-IP":       "198.51.100.10",
			},
			remoteAddr: "192.168.0.1:8080",
			expected:   "203.0.113.1",
		},
		{
			name:       "Fallback to RemoteAddr",
			headers:    map[string]string{},
			remoteAddr: "192.168.0.5:8080",
			expected:   "192.168.0.5:8080", // It gets raw RemoteAddr as defined in our function
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			req.RemoteAddr = tt.remoteAddr

			ip := getIP(req)
			if ip != tt.expected {
				t.Errorf("getIP() = %q, want %q", ip, tt.expected)
			}
		})
	}
}

func TestTelemetryMiddleware_Wrap(t *testing.T) {
	middleware := NewTelemetryMiddleware()

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("OK"))
	})

	wrapped := middleware.Wrap(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/test-route", nil)
	req.Header.Set("X-Request-Id", "test-id-123")
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	// Check response status
	if rec.Code != http.StatusAccepted {
		t.Errorf("Expected status %d, got %d", http.StatusAccepted, rec.Code)
	}

	// Check if Request ID is injected in Response Headers
	if rec.Header().Get("X-Request-Id") != "test-id-123" {
		t.Errorf("Expected X-Request-Id 'test-id-123', got %q", rec.Header().Get("X-Request-Id"))
	}
}
