package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 529 — Fitness Coach
A prancheta da academia, sem sair da sua máquina: volume, 1RM estimado,
progressão dupla, zonas de FC e aderência — tudo calculado localmente.

Uso:
  ara529 demo               duas semanas da Marina (fictícia), determinística
  ara529 analisar [arq]     analisa um registro JSON (sem arq: entrada padrão)
  ara529 serve [porta]      prancheta web em http://127.0.0.1:5290 (só local)
  ara529 grafico [arquivo]  gera o SVG de volume da demo
                            (padrão: assets/grafico.svg)
  ara529 versao             mostra a versão
  ara529 help               esta ajuda

Formato do registro: veja exemplo/treino-exemplo.json.
Ressalva: estimativas de treino não substituem profissional de educação
física nem de saúde.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 529 Fitness Coach %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar", "analise":
		if err := comandoAnalisar(args[1:], os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 5290
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func comandoAnalisar(args []string, entrada io.Reader, saida io.Writer) error {
	var dados []byte
	var err error
	if len(args) > 0 && args[0] != "-" {
		dados, err = os.ReadFile(args[0])
	} else {
		dados, err = io.ReadAll(io.LimitReader(entrada, 4<<20))
	}
	if err != nil {
		return err
	}
	a, err := analisarRegistroJSON(dados)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(saida)
	enc.SetIndent("", "  ")
	return enc.Encode(a)
}
