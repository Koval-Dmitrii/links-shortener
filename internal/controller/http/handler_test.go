package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Koval-Dmitrii/links-shortener/internal/repository/inmemory"
	"github.com/Koval-Dmitrii/links-shortener/internal/usecase/link"
)

const (
	testCodeLength   = 10
	testCodeAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()

	generator, err := link.NewRandomGenerator(testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new generator: %v", err)
	}
	service, err := link.NewService(inmemory.NewInMemoryRepository(), generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return NewHandler(service).Routes()
}

func TestHandleShortenAndResolve(t *testing.T) {
	t.Parallel()

	handler := newTestServer(t)

	body := []byte(`{"url":"https://example.com/some/path?x=1"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
	}

	var shortenResp struct {
		Code     string `json:"code"`
		ShortURL string `json:"short_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shortenResp); err != nil {
		t.Fatalf("decode shorten response: %v", err)
	}
	if !link.IsCodeValid(shortenResp.Code, testCodeLength, testCodeAlphabet) {
		t.Fatalf("invalid code in response: %s", shortenResp.Code)
	}

	resolveReq := httptest.NewRequest(http.MethodGet, "/api/v1/resolve?code="+shortenResp.Code, nil)
	resolveRec := httptest.NewRecorder()
	handler.ServeHTTP(resolveRec, resolveReq)

	if resolveRec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%s", resolveRec.Code, resolveRec.Body.String())
	}

	var resolveResp struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(resolveRec.Body.Bytes(), &resolveResp); err != nil {
		t.Fatalf("decode resolve response: %v", err)
	}
	if resolveResp.URL != "https://example.com/some/path?x=1" {
		t.Fatalf("unexpected resolved url: %s", resolveResp.URL)
	}
}

func TestHandleShortenInvalidBody(t *testing.T) {
	t.Parallel()

	handler := newTestServer(t)

	tests := []struct {
		name string
		body string
	}{
		{
			name: "wrong type",
			body: `{"url":1}`,
		},
		{
			name: "unknown field",
			body: `{"url":"https://example.com","extra":"x"}`,
		},
		{
			name: "multiple JSON objects",
			body: `{"url":"https://example.com"}{"url":"https://example.org"}`,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewReader([]byte(tc.body)))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestHandleResolveErrors(t *testing.T) {
	t.Parallel()

	handler := newTestServer(t)

	tests := []struct {
		name       string
		query      string
		wantStatus int
	}{
		{
			name:       "not found",
			query:      "/api/v1/resolve?code=Abcdef123_",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "without code",
			query:      "/api/v1/resolve",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, tc.query, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestHandleRedirect(t *testing.T) {
	t.Parallel()

	handler := newTestServer(t)

	// First, create a short link
	body := []byte(`{"url":"https://example.com/redirect-test"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("shorten failed: %d body=%s", rec.Code, rec.Body.String())
	}

	var shortenResp struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &shortenResp); err != nil {
		t.Fatalf("decode shorten response: %v", err)
	}

	// Test redirect
	redirectReq := httptest.NewRequest(http.MethodGet, "/"+shortenResp.Code, nil)
	redirectRec := httptest.NewRecorder()
	handler.ServeHTTP(redirectRec, redirectReq)

	if redirectRec.Code != http.StatusFound {
		t.Fatalf("expected 302 Found, got %d body=%s", redirectRec.Code, redirectRec.Body.String())
	}

	location := redirectRec.Header().Get("Location")
	if location != "https://example.com/redirect-test" {
		t.Fatalf("unexpected Location header: %s", location)
	}
}

func TestHandleRedirectNotFound(t *testing.T) {
	t.Parallel()

	handler := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}
