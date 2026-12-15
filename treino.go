package main

// treino.go — núcleo do ARA 529 Fitness Coach.
//
// Tudo é cálculo local e determinístico sobre o registro de treino que a
// própria pessoa mantém (JSON): volume (tonelagem), 1RM estimado pela
// fórmula de Epley, progressão dupla para a próxima carga, zonas de
// frequência cardíaca por Karvonen (FCmáx de Tanaka), aderência à meta
// semanal, tendência do volume por regressão linear simples e gasto
// energético estimado por MET. Nenhuma integração externa, nenhuma IA.
//
// Ressalva: estimativas de treino não substituem profissional de educação
// física nem de saúde. Dor, tontura ou condição médica pedem avaliação
// profissional antes de treinar.

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type Serie struct {
	Reps    int     `json:"reps"`
	CargaKg float64 `json:"cargaKg"`
	RPE     float64 `json:"rpe,omitempty"` // esforço percebido 1–10 (0 = não informado)
}

type Exercicio struct {
	Nome    string  `json:"nome"`
	Grupo   string  `json:"grupo"`
	RepsMin int     `json:"repsMin"` // faixa-alvo de repetições
	RepsMax int     `json:"repsMax"`
	Series  []Serie `json:"series"`
}

type Sessao struct {
	Data       string      `json:"data"` // AAAA-MM-DD
	DuracaoMin float64     `json:"duracaoMin"`
	MET        float64     `json:"met"` // intensidade média da sessão
	Exercicios []Exercicio `json:"exercicios"`
}

type Registro struct {
	Atleta            string   `json:"atleta"`
	Idade             int      `json:"idade"`
	PesoKg            float64  `json:"pesoKg"`
	FCRepouso         int      `json:"fcRepouso"`
	MetaSessoesSemana float64  `json:"metaSessoesSemana"`
	Sessoes           []Sessao `json:"sessoes"`
}

func analisarRegistroJSON(dados []byte) (Analise, error) {
	var r Registro
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Analise{}, fmt.Errorf("JSON do registro inválido: %w", err)
	}
	return analisar(r)
}

func validar(r Registro) error {
	if r.Idade < 10 || r.Idade > 110 {
		return fmt.Errorf("idade fora da faixa plausível (10–110): %d", r.Idade)
	}
	if r.PesoKg <= 0 || r.PesoKg > 500 {
		return fmt.Errorf("pesoKg fora da faixa plausível: %v", r.PesoKg)
	}
	if r.FCRepouso < 30 || r.FCRepouso > 120 {
		return fmt.Errorf("fcRepouso fora da faixa plausível (30–120 bpm): %d", r.FCRepouso)
	}
	if r.MetaSessoesSemana <= 0 || r.MetaSessoesSemana > 14 {
		return fmt.Errorf("metaSessoesSemana fora da faixa plausível: %v", r.MetaSessoesSemana)
	}
	if len(r.Sessoes) == 0 {
		return fmt.Errorf("registro sem sessões")
	}
	for _, s := range r.Sessoes {
		if _, err := time.Parse("2006-01-02", s.Data); err != nil {
			return fmt.Errorf("data de sessão inválida (use AAAA-MM-DD): %q", s.Data)
		}
		if s.DuracaoMin <= 0 || s.DuracaoMin > 600 {
			return fmt.Errorf("duracaoMin fora da faixa plausível na sessão %s: %v", s.Data, s.DuracaoMin)
		}
		if s.MET <= 0 || s.MET > 25 {
			return fmt.Errorf("met fora da faixa plausível na sessão %s: %v", s.Data, s.MET)
		}
		if len(s.Exercicios) == 0 {
			return fmt.Errorf("sessão %s sem exercícios", s.Data)
		}
		for _, e := range s.Exercicios {
			if strings.TrimSpace(e.Nome) == "" {
				return fmt.Errorf("exercício sem nome na sessão %s", s.Data)
			}
			if e.RepsMin < 1 || e.RepsMax < e.RepsMin || e.RepsMax > 100 {
				return fmt.Errorf("faixa de reps inválida em %q: %d–%d", e.Nome, e.RepsMin, e.RepsMax)
			}
			if len(e.Series) == 0 {
				return fmt.Errorf("exercício %q sem séries na sessão %s", e.Nome, s.Data)
			}
			for _, sr := range e.Series {
				if sr.Reps < 1 || sr.Reps > 200 {
					return fmt.Errorf("reps fora da faixa plausível em %q: %d", e.Nome, sr.Reps)
				}
				if sr.CargaKg < 0 || sr.CargaKg > 1000 {
					return fmt.Errorf("cargaKg fora da faixa plausível em %q: %v", e.Nome, sr.CargaKg)
				}
				if sr.RPE < 0 || sr.RPE > 10 {
					return fmt.Errorf("rpe fora da faixa 0–10 em %q: %v", e.Nome, sr.RPE)
				}
			}
		}
	}
	return nil
}

// volumeSerie é a tonelagem de uma série: reps × carga (kg).
func volumeSerie(s Serie) float64 { return float64(s.Reps) * s.CargaKg }

func volumeExercicio(e Exercicio) float64 {
	total := 0.0
	for _, s := range e.Series {
		total += volumeSerie(s)
	}
	return total
}

func volumeSessao(s Sessao) float64 {
	total := 0.0
	for _, e := range s.Exercicios {
		total += volumeExercicio(e)
	}
	return total
}

// umRM estima a carga máxima para 1 repetição pela fórmula de Epley:
// 1RM = carga × (1 + reps/30). É estimativa — fica menos precisa acima
// de ~12 reps e não é um teste de carga máxima de verdade.
func umRM(cargaKg float64, reps int) float64 {
	if reps <= 1 {
		return cargaKg
	}
	return cargaKg * (1 + float64(reps)/30)
}

// kcalMET estima o gasto da sessão: kcal = MET × peso(kg) × horas.
func kcalMET(met, pesoKg, duracaoMin float64) float64 {
	return met * pesoKg * duracaoMin / 60
}

// fcMaxTanaka estima a FC máxima: 208 − 0,7 × idade.
func fcMaxTanaka(idade int) float64 { return 208 - 0.7*float64(idade) }

type Zona struct {
	Nome   string  `json:"nome"`
	MinPct float64 `json:"minPct"`
	MaxPct float64 `json:"maxPct"`
	MinBPM int     `json:"minBpm"`
	MaxBPM int     `json:"maxBpm"`
}

// zonasKarvonen monta as 5 zonas pela frequência de reserva:
// alvo = FCrepouso + pct × (FCmáx − FCrepouso).
func zonasKarvonen(idade, fcRepouso int) []Zona {
	maxima := fcMaxTanaka(idade)
	reserva := maxima - float64(fcRepouso)
	faixas := []struct {
		nome     string
		min, max float64
	}{
		{"Z1 recuperação", 0.50, 0.60},
		{"Z2 base aeróbica", 0.60, 0.70},
		{"Z3 ritmo", 0.70, 0.80},
		{"Z4 limiar", 0.80, 0.90},
		{"Z5 máximo", 0.90, 1.00},
	}
	zonas := make([]Zona, 0, len(faixas))
	for _, f := range faixas {
		zonas = append(zonas, Zona{
			Nome:   f.nome,
			MinPct: f.min * 100,
			MaxPct: f.max * 100,
			MinBPM: int(math.Round(float64(fcRepouso) + f.min*reserva)),
			MaxBPM: int(math.Round(float64(fcRepouso) + f.max*reserva)),
		})
	}
	return zonas
}

type Sugestao struct {
	Exercicio    string  `json:"exercicio"`
	Acao         string  `json:"acao"` // "subir", "manter" ou "reduzir"
	CargaAtualKg float64 `json:"cargaAtualKg"`
	ProximaKg    float64 `json:"proximaKg"`
	Motivo       string  `json:"motivo"`
}

// sugerirProxima aplica progressão dupla sobre a última sessão do
// exercício: só sobe a carga quando TODAS as séries bateram o topo da
// faixa de reps sem esforço máximo; reduz quando o esforço estourou e as
// reps ficaram abaixo do piso; nos demais casos mantém e mira +1 rep.
func sugerirProxima(e Exercicio) Sugestao {
	carga := 0.0
	menorReps := math.MaxInt
	maiorRPE := 0.0
	for _, s := range e.Series {
		if s.CargaKg > carga {
			carga = s.CargaKg
		}
		if s.Reps < menorReps {
			menorReps = s.Reps
		}
		if s.RPE > maiorRPE {
			maiorRPE = s.RPE
		}
	}
	sug := Sugestao{Exercicio: e.Nome, CargaAtualKg: carga}
	switch {
	case menorReps >= e.RepsMax && maiorRPE <= 8.5:
		incremento := 1.0
		if carga >= 50 {
			incremento = 2.5
		}
		sug.Acao = "subir"
		sug.ProximaKg = carga + incremento
		sug.Motivo = fmt.Sprintf("todas as séries no topo da faixa (%d reps) com RPE ≤ 8,5: +%s kg e voltar ao piso de %d reps",
			e.RepsMax, num(incremento, 1), e.RepsMin)
	case menorReps < e.RepsMin && maiorRPE >= 9.5:
		sug.Acao = "reduzir"
		sug.ProximaKg = math.Round(carga*0.95*2) / 2 // −5%, arredondado a 0,5 kg
		sug.Motivo = fmt.Sprintf("série abaixo do piso (%d < %d reps) com RPE %s: −5%% para recuperar a faixa",
			menorReps, e.RepsMin, num(maiorRPE, 1))
	default:
		sug.Acao = "manter"
		sug.ProximaKg = carga
		sug.Motivo = fmt.Sprintf("dentro da faixa %d–%d reps: manter a carga e mirar +1 rep na série mais fraca (%d)",
			e.RepsMin, e.RepsMax, menorReps)
	}
	return sug
}

// regressaoLinear devolve inclinação e intercepto de y = a·x + b
// (mínimos quadrados). Com menos de 2 pontos, inclinação 0.
func regressaoLinear(xs, ys []float64) (inclinacao, intercepto float64) {
	n := float64(len(xs))
	if len(xs) < 2 {
		if len(ys) == 1 {
			return 0, ys[0]
		}
		return 0, 0
	}
	var sx, sy, sxx, sxy float64
	for i := range xs {
		sx += xs[i]
		sy += ys[i]
		sxx += xs[i] * xs[i]
		sxy += xs[i] * ys[i]
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return 0, sy / n
	}
	inclinacao = (n*sxy - sx*sy) / den
	intercepto = (sy - inclinacao*sx) / n
	return inclinacao, intercepto
}

type ResumoSessao struct {
	Data       string  `json:"data"`
	VolumeKg   float64 `json:"volumeKg"`
	Series     int     `json:"series"`
	Reps       int     `json:"reps"`
	DuracaoMin float64 `json:"duracaoMin"`
	Kcal       float64 `json:"kcalEstimadas"`
}

type ResumoExercicio struct {
	Nome        string  `json:"nome"`
	Grupo       string  `json:"grupo"`
	VolumeKg    float64 `json:"volumeKg"`
	Melhor1RMKg float64 `json:"melhor1rmKg"`
	Sessoes     int     `json:"sessoes"`
}

type Analise struct {
	Atleta               string             `json:"atleta"`
	Sessoes              int                `json:"sessoes"`
	PeriodoDias          int                `json:"periodoDias"`
	VolumeTotalKg        float64            `json:"volumeTotalKg"`
	VolumeMedioSessaoKg  float64            `json:"volumeMedioSessaoKg"`
	TendenciaKgPorSessao float64            `json:"tendenciaKgPorSessao"`
	VariacaoVolumePct    float64            `json:"variacaoVolumePct"` // última × primeira sessão
	SessoesPorSemana     float64            `json:"sessoesPorSemana"`
	AderenciaPct         float64            `json:"aderenciaPct"` // vs meta semanal
	KcalTotalEstimadas   float64            `json:"kcalTotalEstimadas"`
	FCMaxEstimada        float64            `json:"fcMaxEstimada"`
	Zonas                []Zona             `json:"zonas"`
	PorSessao            []ResumoSessao     `json:"porSessao"`
	PorExercicio         []ResumoExercicio  `json:"porExercicio"`
	VolumePorGrupo       map[string]float64 `json:"volumePorGrupo"`
	Sugestoes            []Sugestao         `json:"sugestoesProximaSessao"`
	Ressalva             string             `json:"ressalva"`
}

const ressalvaSaude = "Estimativas locais de treino (Epley, Karvonen/Tanaka, MET): não substituem profissional de educação física nem de saúde. Dor, tontura, falta de ar ou condição médica pedem avaliação profissional antes de treinar."

func analisar(r Registro) (Analise, error) {
	if err := validar(r); err != nil {
		return Analise{}, err
	}
	sessoes := make([]Sessao, len(r.Sessoes))
	copy(sessoes, r.Sessoes)
	sort.Slice(sessoes, func(i, j int) bool { return sessoes[i].Data < sessoes[j].Data })

	a := Analise{
		Atleta:         r.Atleta,
		Sessoes:        len(sessoes),
		VolumePorGrupo: map[string]float64{},
		FCMaxEstimada:  arredondar(fcMaxTanaka(r.Idade), 1),
		Zonas:          zonasKarvonen(r.Idade, r.FCRepouso),
		Ressalva:       ressalvaSaude,
	}

	porExercicio := map[string]*ResumoExercicio{}
	ultimaPorExercicio := map[string]Exercicio{}
	var xs, ys []float64
	for i, s := range sessoes {
		vol := volumeSessao(s)
		series, reps := 0, 0
		for _, e := range s.Exercicios {
			series += len(e.Series)
			for _, sr := range e.Series {
				reps += sr.Reps
			}
			a.VolumePorGrupo[e.Grupo] += volumeExercicio(e)
			res, ok := porExercicio[e.Nome]
			if !ok {
				res = &ResumoExercicio{Nome: e.Nome, Grupo: e.Grupo}
				porExercicio[e.Nome] = res
			}
			res.VolumeKg += volumeExercicio(e)
			res.Sessoes++
			for _, sr := range e.Series {
				if v := umRM(sr.CargaKg, sr.Reps); v > res.Melhor1RMKg {
					res.Melhor1RMKg = v
				}
			}
			ultimaPorExercicio[e.Nome] = e
		}
		kcal := kcalMET(s.MET, r.PesoKg, s.DuracaoMin)
		a.PorSessao = append(a.PorSessao, ResumoSessao{
			Data: s.Data, VolumeKg: vol, Series: series, Reps: reps,
			DuracaoMin: s.DuracaoMin, Kcal: arredondar(kcal, 0),
		})
		a.VolumeTotalKg += vol
		a.KcalTotalEstimadas += kcal
		xs = append(xs, float64(i))
		ys = append(ys, vol)
	}

	primeira, _ := time.Parse("2006-01-02", sessoes[0].Data)
	ultima, _ := time.Parse("2006-01-02", sessoes[len(sessoes)-1].Data)
	a.PeriodoDias = int(ultima.Sub(primeira).Hours()/24) + 1
	semanas := float64(a.PeriodoDias) / 7
	a.SessoesPorSemana = arredondar(float64(len(sessoes))/semanas, 2)
	a.AderenciaPct = arredondar(100*a.SessoesPorSemana/r.MetaSessoesSemana, 1)
	a.VolumeMedioSessaoKg = arredondar(a.VolumeTotalKg/float64(len(sessoes)), 1)
	a.KcalTotalEstimadas = arredondar(a.KcalTotalEstimadas, 0)
	inclinacao, _ := regressaoLinear(xs, ys)
	a.TendenciaKgPorSessao = arredondar(inclinacao, 1)
	if ys[0] > 0 {
		a.VariacaoVolumePct = arredondar(100*(ys[len(ys)-1]-ys[0])/ys[0], 1)
	}
	for grupo, v := range a.VolumePorGrupo {
		a.VolumePorGrupo[grupo] = arredondar(v, 1)
	}

	nomes := make([]string, 0, len(porExercicio))
	for nome := range porExercicio {
		nomes = append(nomes, nome)
	}
	sort.Strings(nomes)
	for _, nome := range nomes {
		res := porExercicio[nome]
		res.VolumeKg = arredondar(res.VolumeKg, 1)
		res.Melhor1RMKg = arredondar(res.Melhor1RMKg, 1)
		a.PorExercicio = append(a.PorExercicio, *res)
		a.Sugestoes = append(a.Sugestoes, sugerirProxima(ultimaPorExercicio[nome]))
	}
	return a, nil
}

func arredondar(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// num formata com vírgula decimal (pt-BR) e separador de milhar com ponto.
func num(v float64, casas int) string {
	s := fmt.Sprintf("%.*f", casas, v)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	inteiro, fracao := s, ""
	if i := strings.Index(s, "."); i >= 0 {
		inteiro, fracao = s[:i], s[i+1:]
	}
	var grupos []string
	for len(inteiro) > 3 {
		grupos = append([]string{inteiro[len(inteiro)-3:]}, grupos...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	grupos = append([]string{inteiro}, grupos...)
	saida := strings.Join(grupos, ".")
	if casas > 0 {
		saida += "," + fracao
	}
	if neg {
		saida = "-" + saida
	}
	return saida
}
