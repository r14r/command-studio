---
title: "Architecture"
permalink: /architecture/
---

## Components
```text
Vue 3 + Nuxt UI (Vite)
  ↓ REST / JSON / SSE
Go webui server
  ├─ Application catalog and discovery
  ├─ Parameter and provider engine
  ├─ Run manager / DAG executor
  ├─ SQLite history
  └─ Project explorer
       ↓
  Native CLI / Just / HTTP
```

| Package | Responsibility |
|---|---|
| src/application | Catalog, providers, workflow planner, discovery |
| src/webui | HTTP, runs, history, progress and explorer |
| src/config | Unified version-3 YAML and atomic writes |
| src/registry | Overlay and validation |
| src/migration | Legacy annotation migration |
| src/executor | Just argv and process creation |
| src/sync | Reconciliation |
| src/model | Native recipe model |

## Execution model
The browser sends an ID and values, not an arbitrary executable. The backend resolves the registered definition, validates values and builds an argv array. Parallel workflow layers run native processes. Status and bounded logs are pushed through SSE, using coalesced cumulative snapshots. SQLite stores execution metadata; resume uses fingerprints instead of storing raw inputs.

## Legacy compatibility
A single studio.yaml schema v3 supplies Just metadata and universal commands. Terminal mode remains available for Just. The release binary embeds Vite assets.

## Source layout

All Go packages live under `src/`; the executable entry point is `src/cmd/command-studio`. The module files remain at the repository root. Vue sources remain in `frontend/`; built assets are copied to `src/webui/public/` for embedding. AI administration assets live beside their Go package in `src/ai/`.
