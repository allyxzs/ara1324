# ARA 1324 · Taller de Fotografía Antigua

[English](README.md) · [Português](README.pt-BR.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1324 logo" width="120">

> Del tema a la exposición, con el presupuesto a la vista.

Crea proyectos inspirados en la fotografía antigua, bandeja a bandeja en el cuarto oscuro. Planifica un proyecto práctico en un proceso histórico: lista de materiales, costos por sesión y por copia, total contra tu presupuesto, cronograma semana a semana y notas de seguridad.

## Qué hace

- Cinco procesos históricos (cianotipia, pinhole, gelatina de plata, albúmina, instantáneo) con tablas de materiales/costos.
- Control de presupuesto con aviso de exceso, cronograma y plan de etapas.
- Demo determinista sin conexión; CLI, API JSON e interfaz web trilingüe.

## Demo sin conexión (salida real)

```text
ARA 1324 · Old Photography Atelier — offline demo (fictional fixed project)
Project "Grandparents street in 1960" in Cyanotype (1842): 4 sessions, 12 prints.
Materials: ferric ammonium citrate, potassium ferricyanide, cotton paper, glass contact frame, UV sunlight.
Costs: starter 45.00 + sessions 24.00 + prints 14.40 = 83.40 (budget 300.00).
Within budget, 216.60 to spare.
Safety: Low toxicity, but wear gloves and keep chemistry away from food areas.
```

## Entrada de ejemplo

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

## Cómo ejecutarlo

Requires Go 1.22+. Zero dependencies, standard library only.

```sh
./bin/ara1324 demo
./bin/ara1324 plan exemplo/projeto.json
./bin/ara1324 grafico assets/grafico.svg
./bin/ara1324 serve          # http://127.0.0.1:13240/
make check
```

The web UI is complete in English (default), Portuguese and Spanish, with a visible EN/PT/ES selector; the choice is saved in `localStorage`. The CLI accepts `--lang en|pt|es`.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1324","porta":13240}`
- `GET /api/demo` → deterministic offline demo as JSON
- `POST /api/plan` → JSON body like the example above

## Captura de la interfaz

![Captura de la interfaz](assets/print.png)

## Gráfico

![Gráfico](assets/grafico.svg)

## Pruebas

```sh
make test
make check   # tests + deterministic chart diff + demo + example
```

Tests cover the core logic, the HTTP API and the trilingual UI/READMEs (same i18n key set in EN/PT/ES, selector, English default, saved preference).

## Privacidad

Local and private: the server binds only to `127.0.0.1:13240`, there is no external network, no CDN, no telemetry and no account. Your input never leaves this machine.

## Límites honestos

Los costos son estimaciones aproximadas de planificación en unidades monetarias genéricas, no presupuestos de proveedores; precios y disponibilidad varían. La química del cuarto oscuro exige ventilación, guantes y normas locales de desecho: sigue las fichas de seguridad, este plan no es un manual de seguridad.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE). Part of the ARA 13xx family (Culture, Memory & Future).
