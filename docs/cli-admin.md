---
title: "admin"
permalink: /cli/admin/
---

Start the administration interface for local AI settings, models and project workflows.

```bash
command-studio admin [options]
```

{% include capture.html file="/assets/terminal/cli-admin.gif" alt="Admin options, starting the administration server and stopping it" %}

Recorded from [docs/tapes/cli-admin.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-admin.tape) in a temporary project.

## What it does

Starts a separate local server on port 8081 and opens a browser window. It offers:

- **AI / Configuration**: select and test a provider (rules, HuggingFace LLM, Ollama or a local OpenAI-compatible server).
- **AI / Models**: search, download and try GGUF models.
- **Workflow**: create, edit, test and delete workflows in the project's `studio.yaml`.

AI settings apply to the whole installation. Workflow changes apply only to the selected project. Testing a workflow executes its real commands.

## Options

| Option | Function |
|---|---|
| `-r`, `--root` | Project whose workflows are edited (default: current directory) |
| `-f`, `--file`, `--justfile` | Explicit justfile |
| `-p`, `--port` | Local port (default: 8081) |
| `--no-browser` | Do not open a browser window |

## Examples

```bash
command-studio admin
command-studio admin -r examples -p 9091
command-studio admin --no-browser
```

```text
Command Studio Administration: http://127.0.0.1:8081
```

See [Local AI administration]({{ '/ai/' | relative_url }}) for providers and models.
