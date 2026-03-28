package middleware

import (
	"net/http"
	"strings"
)

type APIKeyAuth struct {
	ValidKeys map[string]bool
}

func NewAPIKeyAuth(keys map[string]bool) *APIKeyAuth {
	return &APIKeyAuth{ValidKeys: keys}
}

func (a *APIKeyAuth) Middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := a.extractKey(r)
		if key == "" || !a.ValidKeys[key] {
			http.Error(w, `{"error": "Unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (a *APIKeyAuth) extractKey(r *http.Request) string {
	// 从 Header 获取
	key := r.Header.Get("X-API-Key")
	if key != "" {
		return key
	}

	// 从 Authorization Bearer 获取
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}

	// 从 Query 参数获取
	key = r.URL.Query().Get("api_key")
	return key
}
