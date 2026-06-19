package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"data-api/internal/config"
	"data-api/internal/domain"

	omniauth "github.com/groundauth/omniauth-sdk/golang"
)

type OmniauthMiddleware struct {
	cfg        *config.Config
	authClient omniauth.Client
}

func NewOmniauthMiddleware(cfg *config.Config) *OmniauthMiddleware {
	// Initialize omniauth SDK with empty credentials since we only do inbound validation
	client := omniauth.NewClient(cfg.OmniauthURL, "", "")
	return &OmniauthMiddleware{
		cfg:        cfg,
		authClient: client,
	}
}

func (m *OmniauthMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !m.cfg.OmniauthToggle {
			// Middleware disabled via env var toggle (ADR 0019)
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "DA-UNAUTH", "Missing or invalid Bearer token")
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		// Token validation logic against OmniauthURL
		if err := m.authClient.Auth().ValidateToken(r.Context(), token); err != nil {
			writeError(w, http.StatusUnauthorized, "DA-UNAUTH", "Token validation failed")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, statusCode int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	env := domain.Envelope{
		Status:  domain.EnvelopeStatusError,
		Message: "[" + code + "] " + msg,
		Data:    domain.EnvelopeData{},
	}
	json.NewEncoder(w).Encode(env)
}
