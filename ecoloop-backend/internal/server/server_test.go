package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterAndLoginFlow(t *testing.T) {
	srv := NewForTests(":0")
	handler := srv.Handler

	registerBody := map[string]any{
		"email":             "owner@ecoloop.md",
		"password":          "strongpass",
		"organization_name": "Green Fork",
		"organization_type": "Donor",
	}

	registerRes := doJSONRequest(t, handler, http.MethodPost, "/auth/register", registerBody, "")
	if registerRes.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", registerRes.Code)
	}

	var registerPayload map[string]any
	decodeJSON(t, registerRes.Body.Bytes(), &registerPayload)
	if registerPayload["role"] != "ORG_ADMIN" {
		t.Fatalf("expected role ORG_ADMIN, got %#v", registerPayload["role"])
	}

	duplicateRes := doJSONRequest(t, handler, http.MethodPost, "/auth/register", registerBody, "")
	if duplicateRes.Code != http.StatusConflict {
		t.Fatalf("expected status 409 for duplicate email, got %d", duplicateRes.Code)
	}

	loginRes := doJSONRequest(t, handler, http.MethodPost, "/auth/login", map[string]any{
		"email":    "owner@ecoloop.md",
		"password": "strongpass",
	}, "")
	if loginRes.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", loginRes.Code)
	}

	var loginPayload map[string]string
	decodeJSON(t, loginRes.Body.Bytes(), &loginPayload)
	token := loginPayload["token"]
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	protectedUnauthorized := doJSONRequest(t, handler, http.MethodGet, "/api/me", nil, "")
	if protectedUnauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 without token, got %d", protectedUnauthorized.Code)
	}

	protectedAuthorized := doJSONRequest(t, handler, http.MethodGet, "/api/me", nil, "Bearer "+token)
	if protectedAuthorized.Code != http.StatusOK {
		t.Fatalf("expected status 200 with token, got %d", protectedAuthorized.Code)
	}

	var mePayload map[string]any
	decodeJSON(t, protectedAuthorized.Body.Bytes(), &mePayload)
	if mePayload["role"] != "ORG_ADMIN" {
		t.Fatalf("expected role ORG_ADMIN in /api/me response, got %#v", mePayload["role"])
	}
}

func TestRegisterValidation(t *testing.T) {
	srv := NewForTests(":0")
	handler := srv.Handler

	res := doJSONRequest(t, handler, http.MethodPost, "/auth/register", map[string]any{
		"email":             "owner@ecoloop.md",
		"password":          "short",
		"organization_name": "Green Fork",
		"organization_type": "Donor",
	}, "")

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for weak password, got %d", res.Code)
	}
}

func TestSwaggerRoute(t *testing.T) {
	srv := NewForTests(":0")
	handler := srv.Handler

	res := doJSONRequest(t, handler, http.MethodGet, "/swagger/index.html", nil, "")
	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200 for swagger route, got %d", res.Code)
	}
}

func doJSONRequest(t *testing.T, handler http.Handler, method, path string, body any, authorization string) *httptest.ResponseRecorder {
	t.Helper()

	var bodyReader *bytes.Reader
	if body == nil {
		bodyReader = bytes.NewReader(nil)
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}

	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func decodeJSON(t *testing.T, data []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode response JSON: %v", err)
	}
}
