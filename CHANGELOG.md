# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 529 — Fitness Coach (Go, só biblioteca padrão),
  agente de domínio da família 5xx: treinos e evolução 100% locais.
- Análise do registro JSON de treino: volume (tonelagem) por sessão,
  exercício e grupo muscular, tendência por regressão linear, aderência
  à meta semanal e gasto estimado por MET.
- 1RM estimado pela fórmula de Epley, zonas de frequência cardíaca por
  Karvonen com FCmáx de Tanaka e sugestão de próxima carga por
  progressão dupla (subir/manter/reduzir a partir da faixa de reps e do
  RPE da última sessão).
- Prancheta de academia em `127.0.0.1:5290`: folha pautada com séries
  riscáveis a lápis, resumo da demo e calculadora de próxima carga;
  API JSON `/api/health`, `/api/demo`, `/api/analisar`, `/api/sugerir`.
- CLI `demo` (determinística, atleta fictícia), `analisar`, `serve`,
  `grafico`, `versao` e `help`; gráfico SVG gerado pelo próprio código.
- Ressalva de saúde clara na UI, no README e na saída da análise:
  estimativas não substituem profissional de educação física nem de
  saúde; nenhuma integração externa ou IA fingida.
