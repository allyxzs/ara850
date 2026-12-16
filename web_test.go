package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v["ok"] != true || v["agente"] != "ara850" || v["porta"] != float64(8500) {
		t.Fatalf("%v", v)
	}
}
func TestPaginaMesaEditor(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	for _, trecho := range []string{"folha de contato", "lupa", "lápis vermelho", "127.0.0.1:8500"} {
		if !strings.Contains(strings.ToLower(rec.Body.String()), trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("cache-control")
	}
}
func TestDemoEEditar(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "O rio que encolheu") {
		t.Fatal("demo")
	}
	corpo := `{"titulo":"T","tema":"escola","data":"2026-12-10","fotos":[{"id":"F1","arquivo":"a.jpg","quem":"Ana","oque":"lê","onde":"biblioteca","quando":"hoje","consentimento":true,"contexto":"ok","notaTecnica":8,"notaNarrativa":8}]}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/editar", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Publicáveis: 1 de 1") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
func TestEditarJSONInvalido(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/editar", strings.NewReader("{")))
	if rec.Code != 400 {
		t.Fatalf("esperava 400, veio %d", rec.Code)
	}
}
