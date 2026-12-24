---
title: "ai"
permalink: /cli/ai/
---

Inspect and test the local AI configuration from the terminal.

```bash
command-studio ai status|doctor|models [--details]|test
```

{% include capture.html file="/assets/terminal/cli-ai.gif" alt="AI status, model details, provider test and doctor output" %}

Recorded from [docs/tapes/cli-ai.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-ai.tape) in a temporary project.

## Subcommands

| Subcommand | Function |
|---|---|
| `ai status` | Show provider, model, enabled state and data directory |
| `ai doctor` | Show platform, resolved model directories, engine availability and configured provider; fails if the embedded engine or its model is missing |
| `ai models` | List catalog models and whether they are installed |
| `ai models --details` | Also show path, storage, repository and installed size |
| `ai test` | Load the configured model and run a small inference, with timings |

With the `rules` provider no model is needed, so `ai test` only confirms that the provider is available. None of these commands downloads models or changes settings; use [admin]({{ '/cli/admin/' | relative_url }}) for that.

## Examples

```bash
command-studio ai status
command-studio ai models --details
```

```text
Provider: rules
Model: qwen2.5-1.5b-instruct-q4_k_m.gguf
Enabled: false
Data: /usr/local/var/command-studio
```

Model directories can be overridden with `DIR_MODELS_*` environment variables, see [Shared model storage]({{ '/ai/' | relative_url }}#shared-model-storage). To use AI for recipe metadata, see [sync]({{ '/cli/sync/' | relative_url }}).
