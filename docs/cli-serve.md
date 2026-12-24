---
title: "serve"
permalink: /cli/serve/
---

Start the local web Studio for a project. This is the default command: `command-studio` and `command-studio serve` are equivalent.

```bash
command-studio serve [options]
```

{% include capture.html file="/assets/terminal/cli-serve.gif" alt="Starting the server, querying the project API and stopping it" %}

Recorded from [docs/tapes/cli-serve.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-serve.tape) in a temporary project.

## What it does

1. Reads `studio.yaml` from the project root and discovers Just recipes through `just --dump`.
2. Validates all commands, parameters and workflows. An invalid configuration stops the start with an error.
3. Binds to `127.0.0.1` only, prints the URL and opens a new browser window.
4. Runs until Ctrl-C. On macOS with a Chromium-based browser, closing the opened window also stops the server.

A project needs a justfile, a `studio.yaml` with commands, or both. Restart the server after configuration changes.

## Options

| Option | Function |
|---|---|
| `--root` | Project directory (default: current directory) |
| `-c`, `--config` | Configuration path, relative to the root or absolute (default: `studio.yaml`) |
| `-f`, `--file`, `--justfile` | Explicit justfile |
| `-p`, `--port` | Local port (default: 8080) |
| `--no-browser` | Do not open a browser window; use for SSH and headless sessions |
| `-s`, `--static` | Serve the frontend from an external directory (development) |
| `-d`, `--debug` | Trace project discovery to stderr |
| `-l`, `--list`, `--filter` | List targets instead of serving, see [list]({{ '/cli/list/' | relative_url }}) |
| `-r`, `--run`, `-P`, `--param` | Execute a target instead of serving, see [run]({{ '/cli/run/' | relative_url }}) |
| `--prompt` | Print the integration prompt, see [prompt]({{ '/cli/prompt/' | relative_url }}) |

Here `-r` means `--run`, not `--root`. In all other commands that accept a project directory, `-r` is `--root`.

## Examples

```bash
command-studio
command-studio --root examples/basic -p 9090
command-studio serve --no-browser --root /path/to/project
```

Expected output:

```text
Command Studio: http://127.0.0.1:8080
```

The [web interface]({{ '/interface/' | relative_url }}) and the [REST API]({{ '/api/' | relative_url }}) are described separately.
