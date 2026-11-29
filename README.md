# Command Studio 0.7.5

A local Go backend and embedded Vue 3 / Nuxt UI frontend for Just recipes, native CLI commands and workflows. Only run trusted project configurations.

```sh
just ci
just build
just install
command-studio help
command-studio serve --help
command-studio -r /path/to/project -p 8080
```

All configuration lives in **studio.yaml**, schema version 3. Just metadata uses the recipes, groups, defaults and patterns mappings; universal commands use applications, commands, parameters, providers and workflows. See examples/parameter/studio.yaml and examples/workflow/studio.yaml. Existing version 2 catalogs can still be read from studio.yaml.

## Migration

```sh
command-studio migrate -r /path/to/project --dry-run
command-studio migrate -r /path/to/project
command-studio check -r /path/to/project
```

Legacy sidecars are only read by migrate, never by the normal launcher. Originals are retained; remove them after checking the unified configuration. Close running applications before migration. Use --remove-inline to remove old annotations with a Justfile backup.

History lives in .studio/state/history.sqlite (existing legacy history remains readable). Logs may contain sensitive output. The server binds to loopback. Node is needed at build time only.

Documentation: just docs-build, just docs-serve. Prompt for project integration: just prompt-studio.

## Local AI

Run `command-studio admin` to configure the managed llama.cpp runtime, download models, and test inference. Install a compatible llama-server separately. Models live in `/usr/local/var/command-studio/models` for the standard installation. See [AI administration](docs/ai.md). Run `just demo-workflow-mixed` for mixed sequential and parallel workflows.

## Source structure

Go sources are under `src/` (entry point `src/cmd/command-studio`); `go.mod` and `go.sum` remain at root. Run `just demo-workflow-complex` to explore a twelve-step workflow with sequential and parallel tasks.

Run `command-studio --list` to list commands and workflows and `command-studio --run <number-or-slug>` to execute them without a browser. Use `--root` to select a project and repeat `--param name=value` to pass parameters.

## Unified showcase

`just demo` launches all six example workflows, individual commands and parameter providers in the single `examples/` project. The older `demo-*` commands open the same showcase.
