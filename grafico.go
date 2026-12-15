package main

// grafico.go — SVG determinístico gerado pelo próprio código: volume
// (tonelagem) de cada sessão da demo, desenhado como barras a lápis
// sobre o papel pautado da prancheta.

import (
	"fmt"
	"html"
	"strings"
)

func graficoSVG() string {
	a, err := analisar(registroDemo())
	if err != nil {
		return "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"460\"></svg>\n"
	}
	const (
		largura, altura = 820, 460
		margemEsq       = 80
		margemDir       = 40
		topo            = 96
		base            = 384
	)
	maximo := 0.0
	for _, s := range a.PorSessao {
		if s.VolumeKg > maximo {
			maximo = s.VolumeKg
		}
	}
	areaW := float64(largura - margemEsq - margemDir)
	passo := areaW / float64(len(a.PorSessao))
	larguraBarra := passo * 0.55

	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\" role=\"img\" aria-label=\"Volume por sessão da demo\">\n", largura, altura, largura, altura)
	b.WriteString("<rect width=\"820\" height=\"460\" fill=\"#f7f2df\"/>\n")
	// Pautas do papel da prancheta.
	for y := 70; y < altura-30; y += 28 {
		fmt.Fprintf(&b, "<line x1=\"0\" y1=\"%d\" x2=\"820\" y2=\"%d\" stroke=\"#b9c9d6\" stroke-width=\"1\"/>\n", y, y)
	}
	b.WriteString("<line x1=\"64\" y1=\"0\" x2=\"64\" y2=\"460\" stroke=\"#d98a8a\" stroke-width=\"2\"/>\n")
	b.WriteString("<text x=\"80\" y=\"46\" font-family=\"Georgia,serif\" font-size=\"26\" fill=\"#33302a\">ARA 529 — volume por sessão (kg)</text>\n")
	fmt.Fprintf(&b, "<text x=\"80\" y=\"72\" font-family=\"Georgia,serif\" font-size=\"15\" fill=\"#6b6455\">Marina (fictícia) · total %s kg · tendência +%s kg/sessão</text>\n",
		num(a.VolumeTotalKg, 0), num(a.TendenciaKgPorSessao, 0))
	for i, s := range a.PorSessao {
		h := (s.VolumeKg / maximo) * float64(base-topo)
		x := float64(margemEsq) + passo*float64(i) + (passo-larguraBarra)/2
		y := float64(base) - h
		fmt.Fprintf(&b, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"4\" fill=\"#3e6b4f\"/>\n", x, y, larguraBarra, h)
		// Hachura de lápis no topo da barra.
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"#2c4f39\" stroke-width=\"3\"/>\n", x, y+2, x+larguraBarra, y+2)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"15\" fill=\"#33302a\">%s</text>\n",
			x+larguraBarra/2, y-8, html.EscapeString(num(s.VolumeKg, 0)))
		rotulo := s.Data[8:10] + "/" + s.Data[5:7]
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#6b6455\">%s</text>\n",
			x+larguraBarra/2, base+24, rotulo)
	}
	fmt.Fprintf(&b, "<line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#33302a\" stroke-width=\"2\"/>\n", margemEsq-8, base, largura-margemDir+8, base)
	b.WriteString("<text x=\"80\" y=\"436\" font-family=\"Georgia,serif\" font-size=\"13\" fill=\"#6b6455\">Tonelagem = Σ reps × carga. Gerado pelo comando grafico do próprio agente.</text>\n")
	b.WriteString("</svg>\n")
	return b.String()
}
