---
title: "Local AI administration"
permalink: /ai/
---

## Setup

Install a compatible llama-server from llama.cpp separately (CPU build on Intel macOS). Configure its executable path in the admin interface. The Go executable starts and stops its own inference process for each classification session; no persistent daemon is required.

```bash
just install
command-studio admin
```

Open http://127.0.0.1:8081. Download a Qwen GGUF model, select it, save settings, and test the saved configuration. Enable AI for automatic use during migration and synchronization. Models are downloaded to /usr/local/var/command-studio/models when installed in /usr/local/bin. The directory is derived from the executable path, not the current project. Global preferences live in settings.json there, separate from the project catalog.

```bash
command-studio ai status
command-studio ai doctor
command-studio ai models
command-studio migrate --ai --dry-run
command-studio sync --ai
command-studio sync --ai --regroup --dry-run
command-studio sync --no-ai
```

The optional Ollama and OpenAI-compatible providers require numeric loopback endpoints, for example http://127.0.0.1:11434 or http://127.0.0.1:8000/v1. They are externally managed. Model downloads use Hugging Face revision metadata and verify SHA-256. No model weights are committed. Review upstream licenses.

AI classifies eligible recipes in batches, with compact inventory context, validates exact IDs, groups, labels and icons, and leaves arguments and parameter definitions intact. New recipes are classified by default; --regroup explicitly allows changing existing metadata. Invalid inference results fall back to rules for automatic AI, while explicit --ai reports an error. Subgroups are represented as Group / Subgroup and rendered as nested navigation. AI is disabled initially.

No fine-tuned model is provided yet. Runtime compatibility and latency must be tested on the target machine. The admin interface uses embedded HTML and requires no separate frontend build.
