package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoints(t *testing.T) {
	router := NewRouter(nil, RouterConfig{
		Environment: "development",
		WebOrigin:   "http://localhost:3000",
	})

	for _, path := range []string{"/", "/health"} {
		t.Run(path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
			}

			var body map[string]string
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body["status"] != "ok" {
				t.Fatalf("expected status body to be ok, got %q", body["status"])
			}
		})
	}
}

func TestDocumentationEndpoints(t *testing.T) {
	router := NewRouter(nil, RouterConfig{Environment: "development", WebOrigin: "http://localhost:3000"})

	tests := []struct {
		path        string
		contentType string
		contains    string
	}{
		{path: "/openapi.yaml", contentType: "application/yaml", contains: "openapi: 3.1.0"},
		{path: "/docs", contentType: "text/html", contains: "SwaggerUIBundle"},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
			}
			if contentType := response.Header().Get("Content-Type"); len(contentType) < len(test.contentType) || contentType[:len(test.contentType)] != test.contentType {
				t.Fatalf("Content-Type = %q, want prefix %q", contentType, test.contentType)
			}
			if !strings.Contains(response.Body.String(), test.contains) {
				t.Fatalf("response does not contain %q", test.contains)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	router := NewRouter(nil, RouterConfig{Environment: "production", WebOrigin: "https://playable.example"})
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	for name, expected := range map[string]string{
		"Content-Security-Policy":   "frame-ancestors 'none'",
		"Permissions-Policy":        "camera=()",
		"Referrer-Policy":           "no-referrer",
		"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
	} {
		if value := response.Header().Get(name); !strings.Contains(value, expected) {
			t.Errorf("%s = %q, want it to contain %q", name, value, expected)
		}
	}
}

func TestCORSAllowsConfiguredOriginAndRejectsOthers(t *testing.T) {
	const allowedOrigin = "https://playable.example"
	router := NewRouter(nil, RouterConfig{Environment: "production", WebOrigin: allowedOrigin})

	allowedRequest := httptest.NewRequest(http.MethodOptions, "/api/v1/games", nil)
	allowedRequest.Header.Set("Origin", allowedOrigin)
	allowedResponse := httptest.NewRecorder()
	router.ServeHTTP(allowedResponse, allowedRequest)
	if allowedResponse.Code != http.StatusNoContent {
		t.Fatalf("allowed preflight status = %d, want %d", allowedResponse.Code, http.StatusNoContent)
	}
	if value := allowedResponse.Header().Get("Access-Control-Allow-Origin"); value != allowedOrigin {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", value, allowedOrigin)
	}

	rejectedRequest := httptest.NewRequest(http.MethodGet, "/health", nil)
	rejectedRequest.Header.Set("Origin", "https://attacker.example")
	rejectedResponse := httptest.NewRecorder()
	router.ServeHTTP(rejectedResponse, rejectedRequest)
	if rejectedResponse.Code != http.StatusForbidden {
		t.Fatalf("rejected origin status = %d, want %d", rejectedResponse.Code, http.StatusForbidden)
	}
	if value := rejectedResponse.Header().Get("Access-Control-Allow-Origin"); value != "" {
		t.Fatalf("rejected origin received Access-Control-Allow-Origin %q", value)
	}
}

func TestWriteRequestBodyLimit(t *testing.T) {
	store := &recordingIdentityStore{}
	router := NewRouter(nil, RouterConfig{
		Environment: "development", WebOrigin: "http://localhost:3000",
		IdentitySecret: "test-secret-that-is-not-used-outside-tests", IdentityStore: store,
	})

	for _, test := range []struct {
		name          string
		contentLength int64
	}{
		{name: "known content length", contentLength: maxRequestBodyBytes + 1},
		{name: "streamed body", contentLength: -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := strings.NewReader(`{"name":"` + strings.Repeat("x", int(maxRequestBodyBytes)) + `"}`)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/games/00000000-0000-4000-8000-000000000001/tag-proposals", body)
			request.ContentLength = test.contentLength
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)

			if response.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusRequestEntityTooLarge)
			}
			if !strings.Contains(response.Body.String(), "request_too_large") {
				t.Fatalf("response body = %q, want request_too_large error", response.Body.String())
			}
		})
	}
}
