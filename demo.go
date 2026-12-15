package main

// demo.go — demonstração determinística e offline: duas semanas de treino
// de uma atleta fictícia (Marina). Os mesmos dados estão em
// exemplo/treino-exemplo.json; um teste garante que os dois batem.

import (
	"fmt"
	"strings"
)

func ex(nome, grupo string, repsMin, repsMax int, cargaKg, rpe float64, reps ...int) Exercicio {
	e := Exercicio{Nome: nome, Grupo: grupo, RepsMin: repsMin, RepsMax: repsMax}
	for i, r := range reps {
		esforco := rpe
		if i == len(reps)-1 && esforco+0.5 <= 10 {
			esforco += 0.5
		}
		e.Series = append(e.Series, Serie{Reps: r, CargaKg: cargaKg, RPE: esforco})
	}
	return e
}

func registroDemo() Registro {
	return Registro{
		Atleta: "Marina (fictícia)", Idade: 34, PesoKg: 68, FCRepouso: 62,
		MetaSessoesSemana: 3,
		Sessoes: []Sessao{
			{Data: "2026-11-30", DuracaoMin: 55, MET: 6, Exercicios: []Exercicio{
				ex("Agachamento livre", "pernas", 8, 12, 40, 7.5, 10, 9, 8),
				ex("Supino reto", "peito", 8, 12, 30, 7.5, 10, 9, 8),
				ex("Remada curvada", "costas", 8, 12, 35, 7.5, 10, 10, 9),
				ex("Levantamento terra", "posterior", 5, 8, 60, 8, 6, 6, 5),
			}},
			{Data: "2026-12-02", DuracaoMin: 58, MET: 6, Exercicios: []Exercicio{
				ex("Agachamento livre", "pernas", 8, 12, 40, 7.5, 11, 10, 9),
				ex("Supino reto", "peito", 8, 12, 30, 8, 11, 10, 9),
				ex("Remada curvada", "costas", 8, 12, 35, 8, 11, 10, 10),
				ex("Levantamento terra", "posterior", 5, 8, 60, 8, 7, 6, 6),
			}},
			{Data: "2026-12-04", DuracaoMin: 60, MET: 6, Exercicios: []Exercicio{
				ex("Agachamento livre", "pernas", 8, 12, 40, 8, 12, 11, 10),
				ex("Supino reto", "peito", 8, 12, 30, 8, 12, 10, 9),
				ex("Remada curvada", "costas", 8, 12, 35, 8, 12, 11, 10),
				ex("Levantamento terra", "posterior", 5, 8, 65, 8.5, 6, 5, 5),
			}},
			{Data: "2026-12-07", DuracaoMin: 57, MET: 6, Exercicios: []Exercicio{
				ex("Agachamento livre", "pernas", 8, 12, 42.5, 8, 10, 9, 9),
				ex("Supino reto", "peito", 8, 12, 32.5, 8, 10, 9, 8),
				ex("Remada curvada", "costas", 8, 12, 37.5, 8, 10, 10, 9),
				ex("Levantamento terra", "posterior", 5, 8, 65, 8.5, 7, 6, 5),
			}},
			{Data: "2026-12-09", DuracaoMin: 59, MET: 6, Exercicios: []Exercicio{
				ex("Agachamento livre", "pernas", 8, 12, 42.5, 8, 12, 11, 10),
				ex("Supino reto", "peito", 8, 12, 32.5, 8.5, 11, 10, 9),
				ex("Remada curvada", "costas", 8, 12, 37.5, 8, 12, 11, 11),
				ex("Levantamento terra", "posterior", 5, 8, 67.5, 8.5, 6, 6, 5),
			}},
			{Data: "2026-12-11", DuracaoMin: 62, MET: 6, Exercicios: []Exercicio{
				ex("Agachamento livre", "pernas", 8, 12, 42.5, 7.5, 12, 12, 12),
				ex("Supino reto", "peito", 8, 12, 32.5, 8.5, 10, 9, 8),
				ex("Remada curvada", "costas", 8, 12, 37.5, 8, 12, 11, 10),
				ex("Levantamento terra", "posterior", 5, 8, 70, 9, 5, 4, 4),
			}},
		},
	}
}

func rodarDemo() string {
	a, err := analisar(registroDemo())
	if err != nil {
		return "erro na demo: " + err.Error() + "\n"
	}
	var b strings.Builder
	b.WriteString("ARA 529 — Fitness Coach · prancheta da Marina (atleta fictícia)\n")
	b.WriteString("Duas semanas riscadas a lápis: 6 sessões, 30/11 a 11/12/2026.\n\n")
	b.WriteString("Sessão      Volume     Séries  Reps   Tempo   Kcal est.\n")
	for _, s := range a.PorSessao {
		fmt.Fprintf(&b, "%s  %8s kg   %3d    %3d   %4s min  %5s\n",
			s.Data, num(s.VolumeKg, 0), s.Series, s.Reps, num(s.DuracaoMin, 0), num(s.Kcal, 0))
	}
	fmt.Fprintf(&b, "\nVolume total: %s kg · média %s kg/sessão · última × primeira: +%s%%\n",
		num(a.VolumeTotalKg, 0), num(a.VolumeMedioSessaoKg, 0), num(a.VariacaoVolumePct, 1))
	fmt.Fprintf(&b, "Tendência (regressão linear): +%s kg de volume por sessão\n", num(a.TendenciaKgPorSessao, 0))
	fmt.Fprintf(&b, "Aderência: %s sessões/semana (meta 3) = %s%% · gasto estimado total: %s kcal\n\n",
		num(a.SessoesPorSemana, 1), num(a.AderenciaPct, 0), num(a.KcalTotalEstimadas, 0))
	b.WriteString("Exercício            Grupo      Volume     1RM est. (Epley)\n")
	for _, e := range a.PorExercicio {
		fmt.Fprintf(&b, "%-20s %-10s %7s kg   %s kg\n", e.Nome, e.Grupo, num(e.VolumeKg, 0), num(e.Melhor1RMKg, 1))
	}
	fmt.Fprintf(&b, "\nFCmáx estimada (Tanaka): %s bpm · zonas de Karvonen (repouso 62 bpm):\n", num(a.FCMaxEstimada, 0))
	for _, z := range a.Zonas {
		fmt.Fprintf(&b, "  %-18s %3d–%3d bpm\n", z.Nome, z.MinBPM, z.MaxBPM)
	}
	b.WriteString("\nPróxima sessão (progressão dupla):\n")
	for _, s := range a.Sugestoes {
		fmt.Fprintf(&b, "  %-20s %s: %s → %s kg — %s\n",
			s.Exercicio, s.Acao, num(s.CargaAtualKg, 1), num(s.ProximaKg, 1), s.Motivo)
	}
	b.WriteString("\n" + ressalvaSaude + "\n")
	return b.String()
}
