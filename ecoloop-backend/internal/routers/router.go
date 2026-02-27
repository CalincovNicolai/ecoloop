package routers

import (
	"net/http"
	"strings"

	"ecoloop/backend/internal/auth"
	"ecoloop/backend/internal/handler"
	"ecoloop/backend/internal/httputil"
)

func New(authService *auth.Service, openAPISpec []byte) http.Handler {
	mux := http.NewServeMux()
	h := handler.NewHTTPHandler(authService, openAPISpec)

	mux.HandleFunc("/healthz", h.Healthz)
	mux.HandleFunc("/docs/openapi.yaml", requireMethod(http.MethodGet, h.OpenAPI))
	mux.HandleFunc("/docs", requireMethod(http.MethodGet, h.SwaggerUI))

	mux.HandleFunc("/swagger/openapi.yaml", requireMethod(http.MethodGet, h.OpenAPI))
	mux.HandleFunc("/swagger/index.html", requireMethod(http.MethodGet, h.SwaggerUI))

	mux.HandleFunc("/auth/register", requireMethod(http.MethodPost, h.Register))
	mux.HandleFunc("/auth/login", requireMethod(http.MethodPost, h.Login))

	mux.Handle("/api/me", requireMethodHandler(http.MethodGet, authMiddleware(authService, http.HandlerFunc(h.CurrentUser))))
	mux.Handle("/api/protected/ping", requireMethodHandler(http.MethodGet, authMiddleware(authService, http.HandlerFunc(h.ProtectedPing))))

	return mux
}

func requireMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		next(w, r)
	}
}

func requireMethodHandler(method string, next http.Handler) http.Handler {
	return requireMethod(method, func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

func authMiddleware(authService *auth.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing authorization header"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid authorization header"})
			return
		}

		claims, err := authService.ParseToken(parts[1])
		if err != nil {
			httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired token"})
			return
		}

		next.ServeHTTP(w, r.WithContext(handler.WithClaims(r.Context(), claims)))
	})
}
