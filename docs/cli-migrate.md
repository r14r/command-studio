---
title: "migrate"
permalink: /cli/migrate/
---

Create `studio.yaml` for a project, or convert older Command Studio metadata to it.

```bash
command-studio migrate [options]
```

{% include capture.html file="/assets/terminal/cli-migrate.gif" alt="Previewing and applying a migration of inline annotations" %}

Recorded from [docs/tapes/cli-migrate.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-migrate.tape) in a temporary project.

## What it does

Discovers the Just recipes, merges inline `# @ui` annotations and legacy configuration files, and writes a version 3 `studio.yaml`. Conflicting or unresolved settings stop the migration. Older configurations are backed up as `.bak` before an upgrade, and legacy files are left in place.

For a project that already uses `studio.yaml` version 3, use [sync]({{ '/cli/sync/' | relative_url }}).

## Options

| Option | Function |
|---|---|
| `-r`, `--root` | Project directory (default: current directory) |
| `-c`, `--config` | Target configuration path |
| `-f`, `--file`, `--justfile` | Explicit justfile |
| `--dry-run` | Print the result without writing |
| `--remove-inline` | Remove migrated annotations from the justfile; creates `justfile.bak` |
| `--backup` | Back up the justfile |
| `--force` | Regenerate all recipe metadata; **manual recipe changes are lost**, other commands are kept |
| `--ai`, `--no-ai` | Force or disable AI metadata |
| `--regroup` | Let AI regroup existing recipes |
| `-d`, `--debug` | Trace discovery to stderr |

An existing `.bak` file is never overwritten; the command stops instead.

## Examples

```bash
command-studio migrate --root /path/to/project --dry-run
command-studio migrate --root /path/to/project
command-studio migrate --remove-inline
```

```text
[ADD] group: Development
[ADD] recipe: test
Set studio.title: project
[OK] Saved /path/to/project/studio.yaml
```

More background: [Just recipes and migration]({{ '/justfile/' | relative_url }}).
