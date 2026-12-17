<p align="center"><img src="assets/demo.gif" alt="ARA 1196 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1196 logo" width="120"></p>

# ARA 1196 — Guía de Primeros Auxilios

**guía de escenarios en lenguaje simple, con pasos, qué no hacer y cuándo llamar a emergencias.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1196/actions/workflows/ci.yml/badge.svg)

> ⚠️ ADVERTENCIA FUERTE: Esta herramienta NO sustituye a los servicios de emergencia ni la atención médica. En una emergencia, llame de inmediato al servicio de emergencia local y siga la orientación profesional.

## Qué hace

ARA 1196: guía de escenarios en lenguaje simple, con pasos, qué no hacer y cuándo llamar a emergencias. Solo biblioteca estándar, cero dependencias. Interfaz trilingüe EN (predeterminado) / PT / ES con selector y preferencia guardada.

## Interfaz

![ARA 1196](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

```bash
./bin/ara1196 demo
./bin/ara1196 guide exemplo/guia.json
./bin/ara1196 grafico assets/grafico.svg
./bin/ara1196 serve   # http://127.0.0.1:11960
make check
```

## Demo determinista

Fictional fixed data, reference date 2026-12-17, fully offline. Run `./bin/ara1196 demo`.

## Entrada de ejemplo

See [`exemplo/guia.json`](exemplo/guia.json).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1196","porta":11960}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/guide` | main analysis (JSON body like the example) |

## Pruebas

```bash
make test
make check
```

## Privacidad

127.0.0.1:11960 only, offline, no telemetry, no CDN, no cloud. Language preference in `localStorage`.

## Límites honestos

ADVERTENCIA FUERTE: Esta herramienta NO sustituye a los servicios de emergencia ni la atención médica. En una emergencia, llame de inmediato al servicio de emergencia local y siga la orientación profesional. Guidance here is general organization/education only, may be incomplete or outdated, and must be checked against current official first-aid training. Never delay calling emergency services to use this tool.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
