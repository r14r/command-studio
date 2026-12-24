---
title: "check"
permalink: /cli/check/
---

Validate `studio.yaml` and verify that it matches the justfile. Nothing is written.

```bash
command-studio check [options]
```

{% include capture.html file="/assets/terminal/cli-check.gif" alt="A successful check, then a failing check after adding a recipe" %}

Recorded from [docs/tapes/cli-check.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-check.tape) in a temporary project.

## What it does

Checks the schema, recipe metadata, commands, parameters and workflow definitions, and compares the configuration with the discovered recipes. It fails if the configuration is missing, invalid or out of date, which makes it suitable for CI and commit hooks.

## Options

| Option | Function |
|---|---|
| `-r`, `--root` | Project directory (default: current directory) |
| `-c`, `--config` | Configuration path |
| `-f`, `--file`, `--justfile` | Explicit justfile |
| `-d`, `--debug` | Trace discovery to stderr |

`--help` shows the options shared with `migrate` and `sync`; those that write or generate metadata have no use here.

## Examples

```bash
command-studio check
command-studio check --root examples/basic
```

```text
[OK] /path/to/project/studio.yaml
```

After a new recipe was added:

```text
[ADD] recipe: lint
check: configuration is not synchronized or invalid
```

`[ADD]` names a missing entry; run [sync]({{ '/cli/sync/' | relative_url }}) to add it.

## Exit status

| Code | Meaning |
|---|---|
| 0 | Valid and synchronized |
| 1 | Missing, invalid or not synchronized |
