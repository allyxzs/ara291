package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if health["agente"] != "ara291" || health["porta"] != float64(2910) {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if demo["ok"] != true {
		t.Fatalf("demo: %v", demo)
	}

	corpo := `{"pessoa":"Teste","metaMinutos":120,"dias":[{"rotulo":"seg","usos":[{"app":"Social","categoria":"social","minutos":90,"notificacoes":10,"aberturas":12}]}]}`
	resp, err = http.Post(servidor.URL+"/api/analisar", "application/json",
		strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("POST status %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = http.Post(servidor.URL+"/api/analisar", "application/json",
		strings.NewReader("{ops"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("POST inválido status %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("página status %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = http.Get(servidor.URL + "/nada")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 404 {
		t.Fatalf("404 esperado, veio %d", resp.StatusCode)
	}
	resp.Body.Close()
}
