package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, obtido, esperado, tolerancia float64) {
	t.Helper()
	if math.Abs(obtido-esperado) > tolerancia {
		t.Errorf("%s: obtido %v, esperado %v (±%v)", nome, obtido, esperado, tolerancia)
	}
}

func TestVolume(t *testing.T) {
	perto(t, "série", volumeSerie(Serie{Reps: 10, CargaKg: 40}), 400, 0.001)
	e := Exercicio{Series: []Serie{{Reps: 10, CargaKg: 40}, {Reps: 8, CargaKg: 40}}}
	perto(t, "exercício", volumeExercicio(e), 720, 0.001)
}

func TestUmRMEpley(t *testing.T) {
	perto(t, "1 rep", umRM(100, 1), 100, 0.001)
	perto(t, "10 reps", umRM(60, 10), 80, 0.001) // 60 × (1+10/30)
	perto(t, "12 reps", umRM(42.5, 12), 59.5, 0.001)
}

func TestKcalMET(t *testing.T) {
	perto(t, "kcal", kcalMET(6, 68, 60), 408, 0.001)
}

func TestZonasKarvonen(t *testing.T) {
	perto(t, "FCmáx Tanaka 34 anos", fcMaxTanaka(34), 184.2, 0.001)
	zonas := zonasKarvonen(34, 62)
	if len(zonas) != 5 {
		t.Fatalf("esperava 5 zonas, veio %d", len(zonas))
	}
	// reserva = 184,2−62 = 122,2; Z2: 62+0,6×122,2=135,3 → 135; 62+0,7×122,2=147,5 → 148
	if zonas[1].MinBPM != 135 || zonas[1].MaxBPM != 148 {
		t.Errorf("Z2 = %d–%d, esperado 135–148", zonas[1].MinBPM, zonas[1].MaxBPM)
	}
	if zonas[4].MaxBPM != 184 {
		t.Errorf("Z5 máx = %d, esperado 184", zonas[4].MaxBPM)
	}
}

func TestSugerirSubir(t *testing.T) {
	e := ex("Agachamento livre", "pernas", 8, 12, 42.5, 7.5, 12, 12, 12)
	s := sugerirProxima(e)
	if s.Acao != "subir" || s.ProximaKg != 43.5 {
		t.Errorf("sugestão = %+v, esperado subir para 43,5", s)
	}
	pesado := ex("Terra", "posterior", 5, 8, 100, 7.5, 8, 8, 8)
	if s := sugerirProxima(pesado); s.ProximaKg != 102.5 {
		t.Errorf("carga ≥50 sobe 2,5: veio %v", s.ProximaKg)
	}
}

func TestSugerirManterEReduzir(t *testing.T) {
	manter := ex("Supino reto", "peito", 8, 12, 32.5, 8.5, 10, 9, 8)
	if s := sugerirProxima(manter); s.Acao != "manter" || s.ProximaKg != 32.5 {
		t.Errorf("manter = %+v", s)
	}
	reduzir := ex("Levantamento terra", "posterior", 5, 8, 70, 9, 5, 4, 4)
	if s := sugerirProxima(reduzir); s.Acao != "reduzir" || s.ProximaKg != 66.5 {
		t.Errorf("reduzir = %+v, esperado 66,5", s)
	}
	// Topo da faixa mas RPE estourado: não sobe.
	estourado := ex("Remada", "costas", 8, 12, 40, 9.5, 12, 12, 12)
	if s := sugerirProxima(estourado); s.Acao == "subir" {
		t.Errorf("RPE 10 não deveria subir: %+v", s)
	}
}

func TestRegressaoLinear(t *testing.T) {
	inc, inter := regressaoLinear([]float64{0, 1, 2, 3}, []float64{10, 20, 30, 40})
	perto(t, "inclinação", inc, 10, 0.001)
	perto(t, "intercepto", inter, 10, 0.001)
	inc, _ = regressaoLinear([]float64{0}, []float64{7})
	perto(t, "um ponto", inc, 0, 0.001)
}

func TestAnaliseDemo(t *testing.T) {
	a, err := analisar(registroDemo())
	if err != nil {
		t.Fatal(err)
	}
	if a.Sessoes != 6 || a.PeriodoDias != 12 {
		t.Errorf("sessões/período = %d/%d, esperado 6/12", a.Sessoes, a.PeriodoDias)
	}
	perto(t, "volume total", a.VolumeTotalKg, 26375, 0.01)
	perto(t, "primeira sessão", a.PorSessao[0].VolumeKg, 3925, 0.01)
	perto(t, "última sessão", a.PorSessao[5].VolumeKg, 4555, 0.01)
	perto(t, "variação %", a.VariacaoVolumePct, 16.1, 0.15)
	perto(t, "sessões/semana", a.SessoesPorSemana, 3.5, 0.01)
	perto(t, "aderência %", a.AderenciaPct, 116.7, 0.1)
	if a.TendenciaKgPorSessao <= 0 {
		t.Errorf("tendência deveria ser positiva: %v", a.TendenciaKgPorSessao)
	}
	acoes := map[string]string{}
	for _, s := range a.Sugestoes {
		acoes[s.Exercicio] = s.Acao
	}
	if acoes["Agachamento livre"] != "subir" || acoes["Levantamento terra"] != "reduzir" ||
		acoes["Supino reto"] != "manter" || acoes["Remada curvada"] != "manter" {
		t.Errorf("ações inesperadas: %v", acoes)
	}
	if !strings.Contains(a.Ressalva, "não substituem") {
		t.Error("ressalva de saúde ausente na análise")
	}
}

func TestExemploBateComDemo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/treino-exemplo.json")
	if err != nil {
		t.Fatal(err)
	}
	doArquivo, err := analisarRegistroJSON(dados)
	if err != nil {
		t.Fatal(err)
	}
	daDemo, _ := analisar(registroDemo())
	perto(t, "volume exemplo × demo", doArquivo.VolumeTotalKg, daDemo.VolumeTotalKg, 0.001)
	perto(t, "kcal exemplo × demo", doArquivo.KcalTotalEstimadas, daDemo.KcalTotalEstimadas, 0.001)
}

func TestValidacao(t *testing.T) {
	r := registroDemo()
	r.Idade = 5
	if _, err := analisar(r); err == nil {
		t.Error("idade 5 deveria falhar")
	}
	r = registroDemo()
	r.Sessoes[0].Exercicios[0].Series[0].RPE = 11
	if _, err := analisar(r); err == nil {
		t.Error("RPE 11 deveria falhar")
	}
	if _, err := analisarRegistroJSON([]byte(`{"atleta":"x","campoInventado":1}`)); err == nil {
		t.Error("campo desconhecido deveria falhar")
	}
	if _, err := analisarRegistroJSON([]byte(`não é json`)); err == nil {
		t.Error("JSON inválido deveria falhar")
	}
}

func TestDemoDeterministica(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Error("demo não é determinística")
	}
	texto := rodarDemo()
	for _, trecho := range []string{"26.375 kg", "subir", "reduzir", "não substituem"} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Error("grafico não é determinístico")
	}
	svg := graficoSVG()
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "4.800") {
		t.Error("grafico sem o volume da maior sessão (4.800)")
	}
}

func TestNumPtBR(t *testing.T) {
	if num(26967.5, 0) != "26.968" || num(43.5, 1) != "43,5" || num(-1234.56, 1) != "-1.234,6" {
		t.Errorf("num: %s %s %s", num(26967.5, 0), num(43.5, 1), num(-1234.56, 1))
	}
}
