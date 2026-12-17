<p align="center"><img src="assets/demo.gif" alt="ARA 1072 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1072 logo" width="120"></p>

# ARA 1072 — Atlas de Estradas

**Um atlas esquemático dos seus trechos e lugares de estrada — por região e estado, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1072/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1072 organiza dados de estradas que você registra — rodovia, região, estado (UF), km inicial/final, lugar, tipo de lugar (posto, pedágio, cidade, mirante, área de descanso, entroncamento) e pavimento (asfalto, concreto, cascalho, terra). Calcula quilômetros cobertos (união de intervalos por rodovia, sobreposições contadas uma vez), extensão e % de cobertura, lacunas sem cobertura entre trechos, o trecho mais longo e agregações por região, estado, tipo de lugar e pavimento, com a listagem completa ordenada por região → estado → rodovia → km.

- Mapa esquemático SVG de rodovias gerado dos seus dados: uma faixa por região, uma linha por rodovia em escala pela própria faixa de km, pontos de lugares coloridos por tipo, lacunas em âmbar tracejado
- Filtros por região, tipo de lugar e busca livre, aplicados ao mapa e à lista
- Barras de km cobertos por região e indicadores em números grandes
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1072](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. (Go, só biblioteca padrão)

```bash
./bin/ara1072 demo
./bin/ara1072 atlas exemplo/trechos.json
./bin/ara1072 grafico assets/grafico.svg
./bin/ara1072 serve   # http://127.0.0.1:10720
make check
```

## Demo determinística

```text
ARA 1072 — Road Atlas (demo, 2026-12-17)
- ROD-040  Central-West GO km    12-110   Planalto Novo          fuel     paved       98 km
- ROD-230  Northeast    BA km     0-72    Costa Serena           city     paved       72 km
- ROD-101  Southeast    RJ km   210-318   Baía Clara             fuel     concrete   108 km
  gap ROD-101 km 160-210 (50 km uncovered)
974 km covered of 1024 km span (95.1%) · 12 segments · 4 highways · 4 regions · 7 states · longest Baía Clara 108 km
```

## Exemplo de entrada

Veja [`exemplo/trechos.json`](exemplo/trechos.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Cada trecho: `{"highway","region","state","km_start","km_end","place","place_type","pavement"}`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1072","porta":10720}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/atlas` | mapeia `{"segments":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:10720`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto organiza dados de estradas que **você** fornece; o mapa é esquemático (faixas por região, linhas em escala por rodovia), **não** é cartografia geográfica nem oficial. Não substitui órgãos rodoviários oficiais, a sinalização da via nem ferramentas de navegação. Siga sempre a sinalização e as orientações oficiais.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
