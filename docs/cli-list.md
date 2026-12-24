---
title: "--list"
permalink: /cli/list/
---

List every command and workflow of a project without starting a server.

```bash
command-studio --list [--filter command|workflow] [--root DIR]
```

{% include capture.html file="/assets/terminal/cli-list.gif" alt="Listing all targets, then workflows only" %}

Recorded from [docs/tapes/cli-list.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-list.tape) in a temporary project.

## What it does

Prints a table with a one-based number, the type, the qualified slug and the description. Commands come first, sorted by group and ID, followed by workflows sorted by ID. Hidden recipes are omitted.

| Column | Meaning |
|---|---|
| NR | Number accepted by `--run`; may change when the configuration changes |
| TYPE | `command` or `workflow` |
| COMMAND / WORKFLOW | Stable slug such as `just:build` or `workflow:parallel-book` |
| DESCRIPTION | Description, or the label if none is set |

## Options

| Option | Function |
|---|---|
| `-l`, `--list` | Print the table |
| `--filter` | Show only `command` or `workflow`; requires `--list` |
| `--root`, `-c`, `-f` | Select project, configuration and justfile |

Filtering keeps the original numbers, so a number always selects the same target in filtered and unfiltered lists. `--list` cannot be combined with `--run`.

## Examples

```bash
command-studio -l
command-studio --list --filter workflow --root examples
```

```text
NR  TYPE      COMMAND / WORKFLOW            DESCRIPTION
39  workflow  workflow:complete-book        Simulated book pipeline; no actual image or PDF generation.
42  workflow  workflow:parallel-book        Render PDF and EPUB concurrently after image generation.
```

The output above is shortened. Continue with [run]({{ '/cli/run/' | relative_url }}).
