# Architecture

- discovery.go: invokes Just's JSON dump with a fixed justfile and working directory; decodes recipes, groups, modules and positional/option metadata.
- desktop.go: Fyne RUN accordion, EXPLORER tab, command details and output console.
- main.go / terminal.go: numbered terminal fallback.
- explorer*.go: migrated editor, preview, file tree and atomic saving.
- No dependency on the Advent book catalog.
- No recipe execution during discovery. Run only recipes in trusted projects. Confirmation heuristics are not a sandbox.
- JSON schema support is limited to recognized fields; unsupported Just features are delegated to the terminal. No dependency lockfile has been generated in this migration environment. Run go mod tidy and commit go.sum after successful local verification.

## Go packages under src/

- model: shared recipe/parameter types, input validation and icon rules.
- justfile: JSON dump decoder.
- config: external YAML schema and persistence.
- registry: deterministic metadata overlay.
- resolver: inferred group and input type.
- sync: reconciliation of native recipes with external configuration.
- executor: argument construction and shared process factory.

The CLI retains adapters and orchestration, legacy source parsing and desktop rendering. Dependencies point from the CLI toward packages under src/, not the reverse.

Migration now owns legacy annotation parsing and safe removal. Registry owns semantic validation. Resolver owns dynamic option execution. Sync supports individual change approval via a callback. Root and example Justfiles store metadata in the unified studio.yaml.

## Persistence and integration verification

Migration owns source stripping, snapshots, backups, validation and coordinated writes. The CLI orchestrates discovery, reconciliation and persistence. Integration tests exercise the real Just binary. Private options providers remain usable but hidden.
