package main

import (
	"encoding/json"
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

func TestHealthReturnsOkJSON(t *testing.T) {
	response := request(t, "/health")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("status = %q, want ok", body.Status)
	}
}

// An unknown path used to return "hello from go app" with status 200.
func TestUnknownPathIsNotFound(t *testing.T) {
	if code := request(t, "/does-not-exist").Code; code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", code)
	}
}
