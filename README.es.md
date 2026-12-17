<p align="center"><img src="assets/demo.gif" alt="ARA 1388 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1388 logo" width="120"></p>

# ARA 1388 — Explorador de Ciudades Históricas

**Un mapa de hitos en neón discreto: conexiones escondidas, curiosidades y una ruta a pie.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1388/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1388 descubre conexiones y curiosidades de ciudades históricas: desde posiciones, siglos y temas de los hitos, puntúa la curiosidad (rareza del tema, edad, aislamiento), conecta hitos cercanos o del mismo tema y planifica una ruta a pie por vecino más cercano desde el punto más curioso.

- Trilingual interface EN (default) / PT / ES with selector and saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Local and private: `127.0.0.1:13880` only, standard library only

## Interfaz

![ARA 1388](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1388 demo
./bin/ara1388 explore exemplo/marcos.json
./bin/ara1388 grafico assets/grafico.svg
./bin/ara1388 serve   # http://127.0.0.1:13880
make check
```

## Demo determinista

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

## Entrada de ejemplo

Ver [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1388","porta":13880}` |
| GET | `/api/demo` | resultado determinista de la demo |
| POST | `/api/explore` | análisis principal (cuerpo JSON como el ejemplo) |

## Pruebas

```bash
make check
```

Las pruebas cubren la puntuación central, los endpoints health/demo de la API, la página trilingüe (diccionarios EN/PT/ES con claves idénticas, selector, preferencia guardada, inglés por defecto) y los tres READMEs enlazándose.

## Privacidad

Corre solo en `127.0.0.1:13880`. Sin red externa, sin CDN, sin telemetría; tus datos nunca salen de tu máquina.

## Límites honestos

Límites honestos: ayuda local de exploración a partir de coordenadas que aportas (cuadrícula abstracta 0–100, no geolocalización real). No sustituye a guías, mapas ni organismos oficiales de patrimonio; respeta las reglas de acceso de cada sitio.

## Licencia

MIT © 2026 allyxzs
