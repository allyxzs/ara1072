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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1072"`) || !strings.Contains(rec.Body.String(), `"porta":10720`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndAtlas(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Porto Azul") || !strings.Contains(rec.Body.String(), `"covered_km":974`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"segments":[{"highway":"H1","region":"South","state":"PR","km_start":0,"km_end":40,"place":"A","place_type":"city","pavement":"paved"}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/atlas", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"coverage_pct":100`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/atlas", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/atlas", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET atlas should 405")
	}
}
