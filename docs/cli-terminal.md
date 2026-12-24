---
title: "terminal"
permalink: /cli/terminal/
---

Use Just recipes through numbered menus in the terminal instead of the browser.

```bash
command-studio terminal [options]
```

{% include capture.html file="/assets/terminal/cli-terminal.gif" alt="Selecting and running a recipe through the terminal menus" %}

Recorded from [docs/tapes/cli-terminal.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-terminal.tape) in a temporary project.

## What it does

1. Choose a group, then a recipe.
2. Enter or select each parameter. Dynamic choices are loaded from their provider recipe.
3. Check the displayed `just` command and answer `y` to run it. Any other answer cancels.

Enter `0` to go back or exit. The terminal interface shows Just recipes only; run other commands and workflows with [`--run`]({{ '/cli/run/' | relative_url }}). Commands with password parameters are shown without their arguments.

## Options

| Option | Function |
|---|---|
| `-r`, `--root` | Project directory (default: current directory) |
| `-c`, `--config` | Configuration path |
| `-f`, `--file`, `--justfile` | Explicit justfile |
| `-d`, `--debug` | Trace discovery, selectors and execution to stderr |

## Example

```bash
command-studio terminal --root examples/basic
```

```text
Basic command examples
1  Development
0 Back / Exit: 1

Development
1  Build demo — Simulate a build with ANSI colors.
2  Failure demo — Return a nonzero exit code for testing error display.
3  Hello — Print a greeting without parameters.
4  test — Run tests.
0 Back / Exit:
```
