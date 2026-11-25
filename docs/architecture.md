---
title: "Architecture"
permalink: /architecture/
---

## Components
```text
Nuxt UI
  ↓ REST / JSON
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
| internal/application | Catalog, providers, workflow planner, discovery |
| internal/webui | HTTP, runs, history, progress and explorer |
| internal/config | Version-1 YAML and atomic writes |
| internal/registry | Overlay and validation |
| internal/migration | Legacy annotation migration |
| internal/executor | Just argv and process creation |
| internal/sync | Reconciliation |
| internal/model | Native recipe model |

## Execution model
The browser sends an ID and values, not an arbitrary executable. The backend resolves the registered definition, validates values and builds an argv array. Parallel workflow layers run native processes. Status and bounded logs are polled. SQLite stores execution metadata; resume uses fingerprints instead of storing raw inputs.

## Legacy compatibility
Just sidecar schema v1 remains supported alongside wizard.yaml v2. Terminal mode remains available. No Fyne frontend.
