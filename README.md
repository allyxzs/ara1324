# ARA 1324 · Old Photography Atelier

[Português](README.pt-BR.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1324 logo" width="120">

> From theme to exhibition, with the budget in sight.

Creates projects inspired by old photography, tray by tray in the darkroom. Plan a hands-on project in a historic process: materials list, per-session and per-print costs, total against your budget, a week-by-week schedule and safety notes.

## What it does

- Five historic processes (cyanotype, pinhole, gelatin silver, albumen, instant) with material/cost tables.
- Budget check with overrun warning, schedule and step plan.
- Deterministic offline demo; CLI, JSON API and trilingual web UI.

## Offline demo (real output)

```text
ARA 1324 · Old Photography Atelier — offline demo (fictional fixed project)
Project "Grandparents street in 1960" in Cyanotype (1842): 4 sessions, 12 prints.
Materials: ferric ammonium citrate, potassium ferricyanide, cotton paper, glass contact frame, UV sunlight.
Costs: starter 45.00 + sessions 24.00 + prints 14.40 = 83.40 (budget 300.00).
Within budget, 216.60 to spare.
Safety: Low toxicity, but wear gloves and keep chemistry away from food areas.
```

## Example input

`exemplo/projeto.json`:

```json
{
  "theme": "Grandparents street in 1960",
  "process": "cyanotype",
  "sessions": 4,
  "prints": 12,
  "budget": 300
}
```

## How to run

Requires Go 1.22+. Zero dependencies, standard library only.

```sh
./bin/ara1324 demo
./bin/ara1324 plan exemplo/projeto.json
./bin/ara1324 grafico assets/grafico.svg
./bin/ara1324 serve          # http://127.0.0.1:13240/
make check
```

The web UI is complete in English (default), Portuguese and Spanish, with a visible EN/PT/ES selector; the choice is saved in `localStorage`. The CLI accepts `--lang en|pt|es`.

## Local API

- `GET /api/health` → `{"ok":true,"agente":"ara1324","porta":13240}`
- `GET /api/demo` → deterministic offline demo as JSON
- `POST /api/plan` → JSON body like the example above

## Screenshot

![Screenshot](assets/print.png)

## Chart

![Chart](assets/grafico.svg)

## Tests

```sh
make test
make check   # tests + deterministic chart diff + demo + example
```

Tests cover the core logic, the HTTP API and the trilingual UI/READMEs (same i18n key set in EN/PT/ES, selector, English default, saved preference).

## Privacy

Local and private: the server binds only to `127.0.0.1:13240`, there is no external network, no CDN, no telemetry and no account. Your input never leaves this machine.

## Honest limits

Costs are rough planning estimates in generic currency units, not supplier quotes; prices and availability vary. Darkroom chemistry needs ventilation, gloves and local disposal rules — follow the product safety sheets, this plan is not a safety manual.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE). Part of the ARA 13xx family (Culture, Memory & Future).
