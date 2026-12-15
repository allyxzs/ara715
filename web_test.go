package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var r Resumo
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil || r.Grupos[0].Total != 5 {
		t.Fatalf("demo via API errada: %+v %v", r, err)
	}
	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("UI: %v", err)
	}
}

func TestAnalisarViaAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	corpo := `{"texto":"2026-12-15T04:00:00Z ERROR api timeout 100ms\n2026-12-15T04:00:10Z ERROR api timeout 200ms"}`
	resp, err := http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	var r Resumo
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil || len(r.Grupos) != 1 || r.Grupos[0].Total != 2 {
		t.Fatalf("analisar via API errado: %+v %v", r, err)
	}
}
