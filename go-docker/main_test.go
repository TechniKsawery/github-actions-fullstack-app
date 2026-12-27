package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func request(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	newServer().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestRoot(t *testing.T) {
	response := request(t, "/")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got, want := response.Body.String(), "hello from go app\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestHealth(t *testing.T) {
	response := request(t, "/health")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got, want := response.Body.String(), "ok\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

// The "/" route also matches every path without a route of its own.
func TestUnknownPathFallsBackToRoot(t *testing.T) {
	response := request(t, "/does-not-exist")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got, want := response.Body.String(), "hello from go app\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}
