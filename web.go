package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, map[string]any{"ok": true, "agente": "ara850", "porta": 8500})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		p := PautaDemo()
		jsonResp(w, map[string]any{"pauta": p, "shotList": ShotList(p), "avaliacoes": Editar(p), "relatorio": Relatorio(p)})
	})
	mux.HandleFunc("/api/editar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", 405)
			return
		}
		var p Pauta
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := dec.Decode(&p); err != nil {
			w.WriteHeader(400)
			jsonResp(w, map[string]any{"erro": "JSON inválido: " + err.Error()})
			return
		}
		jsonResp(w, map[string]any{"shotList": ShotList(p), "avaliacoes": Editar(p), "relatorio": Relatorio(p)})
	})
	return cabecalhos(mux)
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func cabecalhos(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", porta), Handler: novoMux(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	fmt.Printf("ARA 850 — mesa do editor em http://127.0.0.1:%d (só nesta máquina; Ctrl+C fecha a redação)\n", porta)
	return srv.ListenAndServe()
}
