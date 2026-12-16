// web.go — HTTP local do ARA 291, só em 127.0.0.1:2910.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const PortaPadrao = 2910
const Versao = "1.0.0"
const limiteCorpo = 1024 * 1024

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func novoMux() http.Handler {
	demo := executarDemo()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, 404, map[string]any{
				"ok": false, "erro": "rota não encontrada: " + r.URL.Path})
			return
		}
		if r.Method != http.MethodGet {
			responderJSON(w, 405, map[string]any{"ok": false, "erro": "método não permitido"})
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Header().Set("cache-control", "no-store")
		_, _ = io.WriteString(w, paginaHTML(demo))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			responderJSON(w, 405, map[string]any{"ok": false, "erro": "método não permitido"})
			return
		}
		responderJSON(w, 200, map[string]any{
			"ok": true, "agente": "ara291", "nome": "Desintoxicação Digital",
			"versao": Versao, "porta": PortaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			responderJSON(w, 405, map[string]any{"ok": false, "erro": "método não permitido"})
			return
		}
		responderJSON(w, 200, map[string]any{"ok": true, "resultado": demo})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, 405, map[string]any{"ok": false, "erro": "use POST /api/analisar"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, limiteCorpo+1))
		if err != nil || len(corpo) > limiteCorpo {
			responderJSON(w, 400, map[string]any{"ok": false, "erro": "corpo da requisição grande demais"})
			return
		}
		var entrada Entrada
		if err := json.Unmarshal(corpo, &entrada); err != nil {
			responderJSON(w, 400, map[string]any{"ok": false, "erro": "corpo não é JSON válido"})
			return
		}
		entrada, err = validarEntrada(entrada)
		if err != nil {
			responderJSON(w, 400, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, 200, map[string]any{"ok": true, "resultado": analisar(entrada)})
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 291 · Desintoxicação Digital em http://%s/\n", endereco)
	fmt.Println("Verde calmo, pausas programadas. Ctrl+C para fechar.")
	return http.ListenAndServe(endereco, novoMux())
}
