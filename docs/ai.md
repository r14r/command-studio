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

## Intel macOS startup errors

Managed inference requests CPU-only execution with --device none and --n-gpu-layers 0. Use a recent runtime supporting these options, or build a compatible llama.cpp revision with Metal disabled. A Metal-enabled executable may fail during initialization even without GPU offload.

For a local CPU-only build from a compatible llama.cpp source checkout:

```bash
cmake -S . -B build-cpu -DCMAKE_BUILD_TYPE=Release -DGGML_METAL=OFF -DGGML_NATIVE=ON -DBUILD_SHARED_LIBS=OFF -DCMAKE_OSX_DEPLOYMENT_TARGET=12.0
cmake --build build-cpu --target llama-server -j 4
```

Set the absolute path to build-cpu/bin/llama-server in administration. This is a build recipe, not a guarantee that every upstream revision supports macOS 12. Startup failures now report bounded runtime output with the generated API key redacted.

## Broken Homebrew GGML linkage (macOS)

If both llama-server --version and Command Studio report Abort trap: 6, inspect dyld output before changing model or GPU settings. For example, llama.cpp 0.5.0 may reference libggml.0.dylib while Homebrew has GGML 1.0.0 installed without that file.

```text
Command Studio -> llama-server -> dyld -> libggml.0.dylib (missing)
```

Diagnose:

```bash
brew list --versions llama.cpp ggml
brew linkage --test llama.cpp
otool -L "$(command -v llama-server)"
ls -l "$(brew --prefix ggml)/lib"
```

Try rebuilding the dependent formula against the installed dependencies:

```bash
brew reinstall llama.cpp
brew linkage --test llama.cpp
llama-server --version
```

If reinstalling fails or requires a newer macOS, use the dedicated CPU build described above, from a compatible upstream revision. Add -DGGML_BACKEND_DL=OFF to disable dynamically loaded backends. Verify the resulting binary with otool -L and --version before copying it into the runtimes directory. Never symlink an incompatible GGML ABI version to the missing library name. Existing GGUF downloads need not be repeated.

In administration set the executable to llama-server-cpu (or its absolute path), save and test again. The managed endpoint is allocated automatically; the external endpoint field is ignored.

References: [Homebrew manpage](https://docs.brew.sh/Manpage), [llama.cpp build documentation](https://github.com/ggml-org/llama.cpp/blob/master/docs/build.md).
