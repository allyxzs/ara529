package main

// web.go — servidor local da prancheta: escuta SÓ em 127.0.0.1:5290,
// sem log de acesso, Cache-Control: no-store. Nada sai da máquina.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/saude", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/analisar", apiAnalisar)
	mux.HandleFunc("/api/sugerir", apiSugerir)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 529 — prancheta pendurada em http://127.0.0.1:%d (só nesta máquina; Ctrl+C tira do gancho)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func exigirMetodo(w http.ResponseWriter, r *http.Request, metodo string) bool {
	if r.Method != metodo {
		w.Header().Set("Allow", metodo)
		erroJSON(w, http.StatusMethodNotAllowed, "use "+metodo+" nesta rota")
		return false
	}
	return true
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta prancheta")
		return
	}
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara529", "nome": "Fitness Coach", "versao": versao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	a, err := analisar(registroDemo())
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, a)
}

func lerCorpo(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	dados, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "não consegui ler o corpo da requisição")
		return nil, false
	}
	return dados, true
}

func apiAnalisar(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodPost) {
		return
	}
	dados, ok := lerCorpo(w, r)
	if !ok {
		return
	}
	a, err := analisarRegistroJSON(dados)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, a)
}

// apiSugerir recebe um exercício (mesmo formato do registro) e devolve
// volume, melhor 1RM estimado e a sugestão de progressão dupla.
func apiSugerir(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodPost) {
		return
	}
	dados, ok := lerCorpo(w, r)
	if !ok {
		return
	}
	var e Exercicio
	if err := json.Unmarshal(dados, &e); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON do exercício inválido: "+err.Error())
		return
	}
	if e.Nome == "" {
		e.Nome = "Exercício"
	}
	// Reaproveita a validação do registro com um invólucro mínimo.
	invólucro := Registro{Atleta: "web", Idade: 30, PesoKg: 70, FCRepouso: 60,
		MetaSessoesSemana: 3, Sessoes: []Sessao{{Data: "2026-01-01", DuracaoMin: 60, MET: 6, Exercicios: []Exercicio{e}}}}
	if err := validar(invólucro); err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	melhor := 0.0
	for _, s := range e.Series {
		if v := umRM(s.CargaKg, s.Reps); v > melhor {
			melhor = v
		}
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"exercicio": e.Nome, "volumeKg": arredondar(volumeExercicio(e), 1),
		"melhor1rmKg": arredondar(melhor, 1), "sugestao": sugerirProxima(e),
		"ressalva": ressalvaSaude,
	})
}
