package handler

import (
	"context"
	"errors"
	"net/http"

	"ecoloop/backend/internal/auth"
	"ecoloop/backend/internal/httputil"
)

type contextKey string

const claimsContextKey contextKey = "authClaims"

type HTTPHandler struct {
	authService *auth.Service
	openAPISpec []byte
}

func NewHTTPHandler(authService *auth.Service, openAPISpec []byte) *HTTPHandler {
	return &HTTPHandler{
		authService: authService,
		openAPISpec: openAPISpec,
	}
}

func (h *HTTPHandler) Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

func (h *HTTPHandler) OpenAPI(w http.ResponseWriter, _ *http.Request) {
	if len(h.openAPISpec) == 0 {
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "openapi spec not available"})
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(h.openAPISpec)
}

func (h *HTTPHandler) SwaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(swaggerHTML))
}

func (h *HTTPHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input auth.RegisterInput
	if err := httputil.ReadJSON(r, &input); err != nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	user, err := h.authService.Register(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrEmailAlreadyExists):
			httputil.WriteJSON(w, http.StatusConflict, map[string]string{"error": "email already exists"})
		case errors.Is(err, auth.ErrWeakPassword), errors.Is(err, auth.ErrInvalidEmail), errors.Is(err, auth.ErrInvalidOrgName), errors.Is(err, auth.ErrInvalidOrgType):
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		default:
			httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		}
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]string{
		"email":             user.Email,
		"organization_name": user.OrganizationName,
		"organization_type": string(user.OrganizationType),
		"role":              user.Role,
	})
}

func (h *HTTPHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input auth.LoginInput
	if err := httputil.ReadJSON(r, &input); err != nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	token, err := h.authService.Login(r.Context(), input)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
			return
		}
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *HTTPHandler) CurrentUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "missing auth claims"})
		return
	}
	httputil.WriteJSON(w, http.StatusOK, claims)
}

func (h *HTTPHandler) ProtectedPing(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "authenticated"})
}

func WithClaims(ctx context.Context, claims auth.Claims) context.Context {
	return context.WithValue(ctx, claimsContextKey, claims)
}

func ClaimsFromContext(ctx context.Context) (auth.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(auth.Claims)
	return claims, ok
}

const swaggerHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <title>EcoLoop API Docs</title>
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      window.ui = SwaggerUIBundle({
        url: '/swagger/openapi.yaml',
        dom_id: '#swagger-ui',
        deepLinking: true
      });
    </script>
  </body>
</html>
`
