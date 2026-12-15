<p align="center">
  <img src="assets/logo.svg" width="96" alt="Prancheta de academia com séries riscadas a lápis">
</p>

<h1 align="center">ARA 529 — Fitness Coach</h1>

<p align="center"><em>Risque a série feita. A próxima carga a prancheta calcula.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Prancheta da Marina: as quatro linhas de séries da sessão de sexta sendo riscadas a lápis, uma a uma">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Prancheta de madeira com presilha de metal, folha pautada e as séries riscadas com check verde">
</p>

O **Fitness Coach** é o agente de domínio de treinos da família ARA 5xx:
uma prancheta de academia que mora na sua máquina. Você mantém um
registro JSON das suas sessões (exercícios, séries, reps, carga, RPE) e
ele calcula **100% localmente**: volume (tonelagem), 1RM estimado,
progressão dupla para a próxima carga, zonas de frequência cardíaca,
aderência à meta semanal, tendência do volume e gasto estimado.

Sem conta, sem nuvem, sem integração com relógio ou aplicativo de
academia, sem IA: é aritmética de treino conhecida (Epley,
Karvonen/Tanaka, MET, regressão linear) sobre os dados que você mesmo
anotou, em Go só com a biblioteca padrão.

> **Ressalva de saúde:** as estimativas daqui (1RM, zonas de FC, kcal)
> **não substituem profissional de educação física nem de saúde**.
> Dor, tontura, falta de ar ou qualquer condição médica pedem avaliação
> profissional antes de treinar. 1RM estimado não é teste de carga
> máxima, e zona de FC estimada não é exame.

## A demo: duas semanas da Marina

`./bin/ara529 demo` analisa o treino fictício da Marina (34 anos, 68 kg,
FC de repouso 62 bpm, meta de 3 sessões/semana) — 6 sessões de
30/11 a 11/12/2026, sempre com os mesmos valores, em qualquer máquina:

| Sessão | Volume | Reps | Tempo | Kcal est. |
|---|---|---|---|---|
| 2026-11-30 | 3.925 kg | 100 | 55 min | 374 |
| 2026-12-02 | 4.325 kg | 110 | 58 min | 394 |
| 2026-12-04 | 4.445 kg | 113 | 60 min | 408 |
| 2026-12-07 | 4.325 kg | 102 | 57 min | 388 |
| 2026-12-09 | 4.800 kg | 114 | 59 min | 401 |
| 2026-12-11 | 4.555 kg | 109 | 62 min | 422 |

- **Volume total: 26.375 kg** (média de 4.396 kg/sessão); última sessão
  **+16,1%** sobre a primeira; tendência por regressão linear de
  **+127 kg de volume por sessão**.
- **Aderência: 3,5 sessões/semana = 117% da meta**; gasto estimado
  total de **2.387 kcal** (MET 6 × 68 kg × duração).
- Melhor 1RM estimado (Epley): levantamento terra **81,7 kg**,
  agachamento **59,5 kg**, remada **52,5 kg**, supino **44,4 kg**.
- FCmáx estimada (Tanaka): **184 bpm**; zonas de Karvonen de
  Z1 123–135 até Z5 172–184 bpm (Z2, base aeróbica: 135–148 bpm).

E a prancheta já deixa a próxima sessão anotada, por **progressão
dupla** (só sobe a carga quando todas as séries batem o topo da faixa
de reps sem esforço máximo):

| Exercício | Decisão | Motivo |
|---|---|---|
| Agachamento livre | **subir** 42,5 → 43,5 kg | 12/12/12 reps com RPE ≤ 8 |
| Supino reto | manter 32,5 kg | dentro da faixa 8–12; mirar +1 rep |
| Remada curvada | manter 37,5 kg | dentro da faixa 8–12; mirar +1 rep |
| Levantamento terra | **reduzir** 70 → 66,5 kg | 4 reps abaixo do piso de 5, RPE 9,5 (−5%) |

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico de barras do volume por sessão, de 3.925 kg a 4.800 kg, sobre papel pautado">
</p>

O gráfico acima é gerado pelo próprio código (`./bin/ara529 grafico`),
byte a byte igual a cada geração — o CI confere com `diff`.

## Como rodar

Requer Go 1.22+ (só para compilar; o lançador compila na primeira
chamada). Sem dependências externas.

```sh
./bin/ara529 demo                                  # demo determinística
./bin/ara529 analisar exemplo/treino-exemplo.json  # seu registro → JSON
cat meu-treino.json | ./bin/ara529 analisar        # ou pela entrada padrão
./bin/ara529 serve                                 # prancheta web local
./bin/ara529 grafico assets/grafico.svg            # regenera o gráfico
./bin/ara529 --version
```

### Formato do registro

Veja [`exemplo/treino-exemplo.json`](exemplo/treino-exemplo.json) (os
mesmos dados da demo). Resumo: `atleta`, `idade`, `pesoKg`,
`fcRepouso`, `metaSessoesSemana` e `sessoes[]`, cada uma com `data`
(AAAA-MM-DD), `duracaoMin`, `met` e `exercicios[]` com `nome`, `grupo`,
faixa-alvo `repsMin`/`repsMax` e `series[]` de `{reps, cargaKg, rpe}`.
Valores implausíveis são recusados com erro claro em português.

## Interface web — a prancheta

`./bin/ara529 serve` pendura a prancheta em
**http://127.0.0.1:5290** (só nesta máquina): placa de madeira,
presilha de metal, folha pautada com margem vermelha. As séries da
sessão de hoje são **riscáveis a lápis** (clique e veja a barra de
progresso), o resumo de duas semanas vem da API local e o formulário
“Qual é a próxima carga?” calcula volume, 1RM estimado e a decisão de
progressão dupla para as séries que você informar.

## API JSON (local)

| Rota | Método | O que devolve |
|---|---|---|
| `/api/health` (ou `/api/saude`) | GET | `{ok, agente, nome, versao}` |
| `/api/demo` | GET | análise completa da demo |
| `/api/analisar` | POST | análise do registro JSON enviado |
| `/api/sugerir` | POST | volume, 1RM est. e sugestão de um exercício |

Erros em JSON com 400/404/405, corpo limitado e
`Cache-Control: no-store`.

## Testes

```sh
make test    # go vet + go test (18 testes)
make check   # testes + gráfico byte a byte + demo + exemplo
```

Os testes cobrem volume, Epley, MET, zonas de Karvonen, os três
desfechos da progressão dupla (incluindo “topo da faixa com RPE
estourado não sobe”), regressão linear, os valores exatos da demo, o
exemplo batendo com a demo, validações e a API (health, página, demo,
sugerir, erros).

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1`, não há
log de acesso, telemetria, conta ou chamada de rede externa. Seu
registro de treino é um arquivo seu, onde você quiser guardá-lo.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
