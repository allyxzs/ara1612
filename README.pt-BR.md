# ARA 1612 · Laboratório de Som e Acústica

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1612 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1612 logo" width="96" align="left">

**Frequência, comprimento de onda e decibéis numa bancada de osciloscópio.**

Laboratório de Som e Acústica is a local, private Go agent (oscilloscope sound wave, accent #22d3ee). Interface trilíngue: inglês padrão, português e espanhol no seletor visível EN/PT/ES, preferência salva em `localStorage`.
Everything runs on your machine: no account, no telemetry, no external
network, zero dependencies (standard library only), server bound to
`127.0.0.1:16120`.

<br clear="left">

![Interface](assets/print.png)

## O que faz

Entradas:
- `frequencyHz` — Frequência (Hz), demo 440, range 1–20000
- `temperatureC` — Temperatura do ar (°C), demo 20, range -40–60
- `distanceM` — Distância (m), demo 10, range 0.1–10000
- `levelAt1mDb` — Nível a 1 m (dB), demo 90, range 0–160

Saídas:
- `speed` — Velocidade do som (m/s)
- `wavelength` — Comprimento de onda (m)
- `periodMs` — Período (ms)
- `travelTime` — Tempo de percurso (s)
- `levelDb` — Nível na distância (dB)

![Gráfico gerado pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1612 demo
ARA 1612 Sound and Acoustics Lab — demo (2026-12-18)
  speed = 343.4200 m/s
  wavelength = 0.7805 m
  periodMs = 2.2727 ms
  travelTime = 0.0291 s
  levelDb = 70.0000 dB
```

## Como rodar

```console
./bin/ara1612 demo
./bin/ara1612 calculate exemplo/input.json
./bin/ara1612 grafico assets/grafico.svg
./bin/ara1612 serve   # http://127.0.0.1:16120
./bin/ara1612 --version
```

`--lang en|pt|es` is accepted on the CLI demo heading.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1612","porta":16120}`
- `GET /api/demo` → demo input and values
- `POST /api/calculate` with the JSON inputs above → `{"values":[...]}`

## Testes

```console
make check
```

Tests cover the physics core against known values, input validation,
the trilingual page (same i18n key set in EN/PT/ES, selector and saved
preference), the three linked READMEs, and the deterministic chart diff.

## Privacidade

Local-first: inputs never leave the machine, the server listens only on
`127.0.0.1:16120`, and there are no external requests, CDNs or telemetry.

## Limites honestos

Estimativa de fonte pontual em campo livre; salas, vento e barreiras mudam muito o nível real. Educational model, not a substitute for professional
measurement, engineering sign-off or official guidance.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
