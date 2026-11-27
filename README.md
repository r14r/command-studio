# Command Studio 0.5.0

Local Go backend and Vue 3 / Nuxt UI 4 frontend. Only run trusted project configurations. The server binds to loopback and executes commands as the host user.

```sh
just ci
just test-integration
just build
just install
command-studio --root /path/to/project
```

Open http://127.0.0.1:8080. Use `command-studio terminal` for the original terminal interface. The canonical Just sidecar is `studio.justfile.yaml`; legacy files remain readable. `studio.yaml` schema v2 supports applications, commands, reusable parameters, providers, imports and workflows. See `examples/universal/studio.yaml`.

Run history lives in `.studio/state/history.sqlite`. Resume requires identical parameters and workflow definition; raw parameters are not stored. Logs may contain sensitive command output. Explorer edits existing UTF-8 files with revision checks and JSON/YAML/XML validation. CLI progress can emit JSONL: `{"type":"progress","current":14,"total":24,"message":"Generating images"}`.

Discovery: native Just, explicit commands, structured `--help-json`, generic help-only subcommands, simple OpenAPI GET operations. See docs/ROADMAP.md for limitations.

## Documentation

The Jekyll handbook is under `docs/`, using the `r14r/github-pages-template` layout. Run `just docs-build` or `just docs-serve`. Generate real media using `just docs-screenshots` and `just docs-vhs` before publishing. The browser capture requires the application to build and run successfully.

## Standalone build (0.5.0)

`just build` builds Vue 3 + Nuxt UI with Vite and embeds the generated assets into `dist/command-studio`. No Node, npm or external web directory is required at runtime. `just build-terminal` remains a Go-only development build. `--static` is an optional development override. The UI receives live execution snapshots via SSE.

## Upgrade from Just Wizard

Use `command-studio migrate --root /path/to/project --dry-run` first, then run without `--dry-run` to migrate legacy Just metadata. Old configuration filenames and the old settings key are readable; existing history is retained in the legacy directory if it exists. For universal catalogs, `wizard.yaml` is still readable; copy it to `studio.yaml` when ready, keeping imported paths valid. The old HTTP request header remains accepted.
