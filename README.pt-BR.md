<p align="center"><img src="assets/demo.gif" alt="ARA 1388 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1388 logo" width="120"></p>

# ARA 1388 — Explorador de Cidades Históricas

**Um mapa de marcos em neon discreto: conexões escondidas, curiosidades e uma rota a pé.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1388/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1388 descobre conexões e curiosidades de cidades históricas: a partir de posições, séculos e temas dos marcos, pontua a curiosidade (raridade do tema, idade, isolamento), liga marcos próximos ou do mesmo tema e planeja uma rota a pé pelo vizinho mais próximo a partir do ponto mais curioso.

- Trilingual interface EN (default) / PT / ES with selector and saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Local and private: `127.0.0.1:13880` only, standard library only

## Interface

![ARA 1388](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1388 demo
./bin/ara1388 explore exemplo/marcos.json
./bin/ara1388 grafico assets/grafico.svg
./bin/ara1388 serve   # http://127.0.0.1:13880
make check
```

## Demo determinística

```text
ARA 1388 — Historic Cities Explorer (demo, 2026-12-17)
- Foundry Chimney      curiosity  68.0 hidden_gem industry · 19th c. · 82,64
- Hilltop Chapel       curiosity  67.9 hidden_gem faith · 17th c. · 72,18
- Lighthouse Steps     curiosity  65.8 hidden_gem sea · 19th c. · 10,22
- Aqueduct Arches      curiosity  62.1 notable    water · 18th c. · 44,40
- Market Cross         curiosity  50.6 notable    trade · 18th c. · 30,58
- Old Customs House    curiosity  50.6 notable    trade · 18th c. · 18,72
6 landmarks · 2 connections · route Foundry Chimney → Aqueduct Arches → Market Cross → Old Customs House → Lighthouse Steps → Hilltop Chapel (198.9)
```

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1388","porta":13880}` |
| GET | `/api/demo` | resultado determinístico da demo |
| POST | `/api/explore` | análise principal (corpo JSON como o exemplo) |

## Testes

```bash
make check
```

Os testes cobrem a pontuação central, os endpoints health/demo da API, a página trilíngue (dicionários EN/PT/ES com chaves idênticas, seletor, preferência salva, inglês padrão) e os três READMEs se linkando.

## Privacidade

Roda só em `127.0.0.1:13880`. Sem rede externa, sem CDN, sem telemetria; seus dados nunca saem da sua máquina.

## Limites honestos

Limites honestos: ajuda local de exploração a partir de coordenadas que você fornece (grade abstrata 0–100, não geolocalização real). Não substitui guias, mapas ou órgãos oficiais de patrimônio; respeite as regras de acesso de cada local.

## Licença

MIT © 2026 allyxzs
