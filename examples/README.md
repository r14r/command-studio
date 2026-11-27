# Runnable demos

From the repository root:

| Recipe | Project | Demonstrates |
|---|---|---|
| just demo-basic | basic | Commands, static select, ANSI colors, failure |
| just demo-workflow | workflow | Sequential/parallel DAG, progress, conditional step |
| just demo-parameter | parameter | Text, number, static/dynamic/dependent dropdowns, file provider, checkbox, path |

Each recipe builds the embedded application and serves on port 8080 by default. Open http://127.0.0.1:8080; stop with Ctrl-C. An optional port argument permits separate instances, e.g. `just demo-workflow 8081`. Python 3 is required for workflow and parameter demos; no external service or API key is needed. All build operations are simulations.

The existing dynamic, modules, legacy-inline and universal examples remain available via `just web examples/universal`. Each configured example uses exactly one studio.yaml for Just metadata, CLI commands and workflows.

## Advanced workflow

`just demo-workflow-complex` launches a twelve-step simulated production pipeline with multiple parallel branches and joins, retry, progress events and conditional publication.
