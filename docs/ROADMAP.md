# 0.4.4 architecture migration

- 0.4.1: embed frontend assets in the Go release executable; retain optional external static override.
- 0.4.2: replace Nuxt framework and Nitro with standalone Vue 3, Vite and Nuxt UI.
- 0.4.3: separate navigation, command form, execution steps, history and explorer from the root application; shared types and API service.
- 0.4.4: event-driven SSE run snapshots, coalesced at 100 ms, reconnect recovery and final status.

The released application requires no Node runtime. Project commands still require their own executables. The terminal-only build has no embedded frontend. SSE currently transfers cumulative bounded output (1 MiB), not incremental log deltas. Full build, dependency lockfile and browser verification remain release gates.
