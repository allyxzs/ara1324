# ARA 1324 · Ateliê de Fotografia Antiga

[English](README.md) · [Español](README.es.md)

![Demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1324 logo" width="120">

> Do tema à exposição, com o orçamento à vista.

Cria projetos inspirados em fotografia antiga, bandeja a bandeja na câmara escura. Planeje um projeto prático num processo histórico: lista de materiais, custos por sessão e por cópia, total contra o orçamento, cronograma semana a semana e notas de segurança.

## O que faz

- Cinco processos históricos (cianotipia, pinhole, gelatina de prata, albumina, instantâneo) com tabelas de materiais/custos.
- Conferência de orçamento com aviso de estouro, cronograma e plano de etapas.
- Demo offline determinística; CLI, API JSON e interface web trilíngue.

## Demo offline (saída real)

```text
ARA 1324 · Old Photography Atelier — offline demo (fictional fixed project)
Project "Grandparents street in 1960" in Cyanotype (1842): 4 sessions, 12 prints.
Materials: ferric ammonium citrate, potassium ferricyanide, cotton paper, glass contact frame, UV sunlight.
Costs: starter 45.00 + sessions 24.00 + prints 14.40 = 83.40 (budget 300.00).
Within budget, 216.60 to spare.
Safety: Low toxicity, but wear gloves and keep chemistry away from food areas.
```

## Entrada de exemplo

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

## Como rodar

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

## Print da interface

![Print da interface](assets/print.png)

## Gráfico

![Gráfico](assets/grafico.svg)

## Testes

```sh
make test
make check   # tests + deterministic chart diff + demo + example
```

Tests cover the core logic, the HTTP API and the trilingual UI/READMEs (same i18n key set in EN/PT/ES, selector, English default, saved preference).

## Privacidade

Local and private: the server binds only to `127.0.0.1:13240`, there is no external network, no CDN, no telemetry and no account. Your input never leaves this machine.

## Limites honestos

Os custos são estimativas grosseiras de planejamento em unidades monetárias genéricas, não orçamentos de fornecedores; preços e disponibilidade variam. Química de câmara escura exige ventilação, luvas e regras locais de descarte — siga as fichas de segurança dos produtos, este plano não é um manual de segurança.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE). Part of the ARA 13xx family (Culture, Memory & Future).
