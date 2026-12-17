package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1388"`) ||
		!strings.Contains(rec.Body.String(), `"porta":13880`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
}
func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"items"`) {
		t.Fatalf("demo %d", rec.Code)
	}
}
func TestExploreEndpoint(t *testing.T) {
	body := `{"places":[{"name":"A","century":18,"theme":"sea","x":10,"y":10}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("explore %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader(`{"places":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty explore should 400, got %d", rec.Code)
	}
}
func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1388") {
		t.Fatalf("page %d", rec.Code)
	}
}
