package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func chamar(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	for _, rota := range []string{"/api/health", "/api/saude"} {
		rec := chamar(t, http.MethodGet, rota, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", rota, rec.Code)
		}
		var corpo map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil || corpo["ok"] != true {
			t.Errorf("%s: corpo inesperado %s", rota, rec.Body.String())
		}
	}
}

func TestPaginaPrancheta(t *testing.T) {
	rec := chamar(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"prancheta", "presilha", "Agachamento livre", "RESSALVA", "/api/sugerir"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("sem Cache-Control: no-store")
	}
}

func TestApiDemo(t *testing.T) {
	rec := chamar(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Sessoes != 6 || len(a.Sugestoes) != 4 || len(a.Zonas) != 5 {
		t.Errorf("demo inesperada: %+v", a)
	}
}

func TestApiSugerir(t *testing.T) {
	corpo := `{"nome":"Agachamento livre","grupo":"pernas","repsMin":8,"repsMax":12,` +
		`"series":[{"reps":12,"cargaKg":42.5,"rpe":8},{"reps":12,"cargaKg":42.5,"rpe":8},{"reps":12,"cargaKg":42.5,"rpe":8}]}`
	rec := chamar(t, http.MethodPost, "/api/sugerir", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		VolumeKg float64  `json:"volumeKg"`
		Sugestao Sugestao `json:"sugestao"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.VolumeKg != 1530 || resp.Sugestao.Acao != "subir" || resp.Sugestao.ProximaKg != 43.5 {
		t.Errorf("resposta inesperada: %+v", resp)
	}
}

func TestApiErros(t *testing.T) {
	if rec := chamar(t, http.MethodGet, "/api/sugerir", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/sugerir: %d, esperado 405", rec.Code)
	}
	if rec := chamar(t, http.MethodPost, "/api/analisar", `{"idade":5}`); rec.Code != http.StatusBadRequest {
		t.Errorf("registro inválido: %d, esperado 400", rec.Code)
	}
	if rec := chamar(t, http.MethodGet, "/nada", ""); rec.Code != http.StatusNotFound {
		t.Errorf("rota desconhecida: %d, esperado 404", rec.Code)
	}
}
