---
title: "--run"
permalink: /cli/run/
---

Execute one command or workflow directly in the terminal, without a server or browser.

```bash
command-studio --run TARGET [--param name=value ...] [--root DIR]
```

{% include capture.html file="/assets/terminal/cli-run.gif" alt="Running a command, a parallel workflow and a failing command" %}

Recorded from [docs/tapes/cli-run.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-run.tape) in a temporary project.

## What it does

Runs the target with the same engine as the web interface, including workflow dependencies, parallel steps, conditions, retries, providers and history. Output is streamed live. A summary with status and duration of every step follows.

**No confirmation is requested**, even for targets marked with `confirm`: naming the target is treated as confirmation.

## Selecting a target

| Form | Example | Note |
|---|---|---|
| Qualified slug | `workflow:parallel-book`, `just:build` | Recommended for scripts |
| Bare name | `hello` | Must be unique, otherwise an error is returned |
| Number | `3` | From [`--list`]({{ '/cli/list/' | relative_url }}); may change with the configuration |

## Options

| Option | Function |
|---|---|
| `-r`, `--run` | Target to execute |
| `-P`, `--param` | Parameter as `name=value`; repeat for more parameters |
| `--root`, `-c`, `-f` | Select project, configuration and justfile |

Unknown or duplicate parameter names are rejected.

## Examples

```bash
command-studio --run hello
command-studio --run workflow:parallel-book -P book=26
command-studio --run workflow:complete-production --root examples -P book=26 -P publish=false
```

End of a successful workflow:

```text
[success] prompts (1.65s)
[success] images (3.14s)
[success] pdf (1.62s)
[success] epub (1.62s)
[success] validate (1.57s)
[OK] parallel-book
```

## Exit status

Success returns 0. Failed or cancelled runs, unknown targets and invalid parameters return 1. Ctrl-C cancels the active run.
