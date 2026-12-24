---
title: "sync"
permalink: /cli/sync/
---

Update `studio.yaml` after recipes or parameters in the justfile have changed.

```bash
command-studio sync [options]
```

{% include capture.html file="/assets/terminal/cli-sync.gif" alt="Synchronizing a newly added recipe interactively" %}

Recorded from [docs/tapes/cli-sync.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-sync.tape) in a temporary project.

## What it does

Compares the justfile with the configuration and adds metadata for new recipes, parameters and groups. Existing metadata is preserved. Entries that no longer exist are reported as stale and removed only with `--prune`. The justfile is never changed.

## Options

| Option | Function |
|---|---|
| `-r`, `--root` | Project directory (default: current directory) |
| `-c`, `--config` | Configuration path |
| `-f`, `--file`, `--justfile` | Explicit justfile |
| `--dry-run` | Print the resulting configuration without writing |
| `--interactive` | Confirm every change |
| `--prune` | Remove stale recipes and parameters |
| `--strict` | Fail if unresolved issues remain |
| `--ai`, `--no-ai` | Force or disable AI metadata for new recipes |
| `--regroup` | Let AI regroup existing recipes |
| `-d`, `--debug` | Trace discovery to stderr |

`--help` also lists `--remove-inline`, `--backup` and `--force`. These are accepted only by [migrate]({{ '/cli/migrate/' | relative_url }}).

## Examples

```bash
command-studio sync --dry-run
command-studio sync --interactive
command-studio sync --prune --strict
command-studio sync --ai --regroup --dry-run
```

```text
[ADD] recipe: lint
[OK] Saved /path/to/project/studio.yaml
```

If nothing changed:

```text
[OK] Already synchronized: /path/to/project/studio.yaml
```
