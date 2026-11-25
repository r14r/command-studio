# 0.3.x implementation roadmap

- 0.3.0: web and universal command catalog.
- 0.3.1: reusable parameters, static/command/file/directory providers, imports, cache.
- 0.3.2: workflow DAG, sequential/parallel layers, retry, conditional steps, polling, cancellation and JSON history.
- 0.3.3: Nuxt workflow dashboard, dependent selections, execution history and read-only project explorer.
- 0.3.4: structured CLI discovery, limited JSON OpenAPI GET adapter, web-default launcher.

Remaining limitations: generic human-readable help parsing, complete OpenAPI support, restart-safe resume, SQLite history, editable file explorer and structured progress events. Native Go and Nuxt verification is required. The local server executes trusted project commands with the host user's permissions; never expose it on a network.
