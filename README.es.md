<p align="center"><img src="assets/demo.gif" alt="ARA 1072 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1072 logo" width="120"></p>

# ARA 1072 — Atlas de Carreteras

**Un atlas esquemático de tus tramos y lugares de carretera — por región y estado, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1072/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1072 organiza datos de carreteras que tú registras — carretera, región, estado (UF), km inicial/final, lugar, tipo de lugar (gasolinera, peaje, ciudad, mirador, área de descanso, cruce) y pavimento (asfalto, hormigón, grava, tierra). Calcula kilómetros cubiertos (unión de intervalos por carretera, solapamientos contados una vez), extensión y % de cobertura, huecos sin cobertura entre tramos, el tramo más largo y agregaciones por región, estado, tipo de lugar y pavimento, con la lista completa ordenada por región → estado → carretera → km.

- Mapa esquemático SVG de carreteras generado desde tus datos: una banda por región, una línea por carretera a escala por su propio rango de km, puntos de lugares coloreados por tipo, huecos en ámbar discontinuo
- Filtros por región, tipo de lugar y búsqueda libre, aplicados al mapa y a la lista
- Barras de km cubiertos por región e indicadores en números grandes
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código

## Interfaz

![ARA 1072](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. (Go, solo biblioteca estándar)

```bash
./bin/ara1072 demo
./bin/ara1072 atlas exemplo/trechos.json
./bin/ara1072 grafico assets/grafico.svg
./bin/ara1072 serve   # http://127.0.0.1:10720
make check
```

## Demo determinista

```text
ARA 1072 — Road Atlas (demo, 2026-12-17)
- ROD-040  Central-West GO km    12-110   Planalto Novo          fuel     paved       98 km
- ROD-230  Northeast    BA km     0-72    Costa Serena           city     paved       72 km
- ROD-101  Southeast    RJ km   210-318   Baía Clara             fuel     concrete   108 km
  gap ROD-101 km 160-210 (50 km uncovered)
974 km covered of 1024 km span (95.1%) · 12 segments · 4 highways · 4 regions · 7 states · longest Baía Clara 108 km
```

## Ejemplo de entrada

Ver [`exemplo/trechos.json`](exemplo/trechos.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Cada tramo: `{"highway","region","state","km_start","km_end","place","place_type","pavement"}`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1072","porta":10720}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/atlas` | mapea `{"segments":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Se ejecuta solo en `127.0.0.1:10720`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto organiza datos de carreteras que **tú** aportas; el mapa es esquemático (bandas por región, líneas a escala por carretera), **no** es cartografía geográfica ni oficial. No sustituye a los organismos viales oficiales, la señalización de la vía ni las herramientas de navegación. Sigue siempre las señales y las indicaciones oficiales.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
