<p align="center"><img src="assets/demo.gif" alt="ARA 1196 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1196 logo" width="120"></p>

# ARA 1196 — Guia de Primeiros Socorros

**guia de cenários em linguagem simples, com passos, o que não fazer e quando chamar emergência.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1196/actions/workflows/ci.yml/badge.svg)

> ⚠️ RESSALVA FORTE: Esta ferramenta NÃO substitui serviço de emergência nem atendimento médico. Em emergência, ligue imediatamente para o serviço de emergência local e siga orientação profissional.

## O que faz

ARA 1196: guia de cenários em linguagem simples, com passos, o que não fazer e quando chamar emergência. Só biblioteca padrão, zero dependências. Interface trilíngue EN (padrão) / PT / ES com seletor e preferência salva.

## Interface

![ARA 1196](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

```bash
./bin/ara1196 demo
./bin/ara1196 guide exemplo/guia.json
./bin/ara1196 grafico assets/grafico.svg
./bin/ara1196 serve   # http://127.0.0.1:11960
make check
```

## Demo determinística

Fictional fixed data, reference date 2026-12-17, fully offline. Run `./bin/ara1196 demo`.

## Entrada de exemplo

See [`exemplo/guia.json`](exemplo/guia.json).

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1196","porta":11960}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/guide` | main analysis (JSON body like the example) |

## Testes

```bash
make test
make check
```

## Privacidade

127.0.0.1:11960 only, offline, no telemetry, no CDN, no cloud. Language preference in `localStorage`.

## Limites honestos

RESSALVA FORTE: Esta ferramenta NÃO substitui serviço de emergência nem atendimento médico. Em emergência, ligue imediatamente para o serviço de emergência local e siga orientação profissional. Guidance here is general organization/education only, may be incomplete or outdated, and must be checked against current official first-aid training. Never delay calling emergency services to use this tool.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
