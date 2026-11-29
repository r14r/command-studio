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

Open http://127.0.0.1:8081. Download a Qwen GGUF model, select it, save settings, and test the saved configuration. Enable AI for automatic use during migration and synchronization. New model downloads use $HOME/shared/models/gguf. Previously downloaded files in the installation data directory's models subfolder remain readable as a fallback. Global preferences live in settings.json there, separate from the project catalog.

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


## Alternative: MacPorts on Intel macOS

MacPorts installs llama.cpp and its GGML dependencies under /opt/local, independently of Homebrew. Keep the Homebrew installation until the replacement works.

```bash
sudo port selfupdate
port info llama.cpp
port variants llama.cpp
sudo port install llama.cpp -metal
port contents llama.cpp | grep bin/
/opt/local/bin/llama-server --version
otool -L /opt/local/bin/llama-server
```

The -metal variant selection disables Metal support in the requested port; inspect installed GGML variants too with `port installed ggml`. Do not forcibly change a shared dependency used by other ports. Verify runtime compatibility on the actual Monterey host.

In Command Studio administration, use the absolute executable path /opt/local/bin/llama-server, save, and test. Existing models remain in /usr/local/var/command-studio/models. Once verified, optionally unlink the Homebrew formula with `brew unlink llama.cpp` (reversible with `brew link llama.cpp`). Use `type -a llama-server` to inspect PATH resolution.

```bash
/opt/local/bin/llama-server \
  --model /usr/local/var/command-studio/models/qwen2.5-0.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8082 --device none --n-gpu-layers 0 --threads 4 --ctx-size 2048
```

From another terminal: `curl http://127.0.0.1:8082/health`. Stop the standalone server with Ctrl-C before running a managed test.

See [MacPorts llama.cpp variants and dependencies](https://ports.macports.org/port/llama.cpp/details/) and [MacPorts installation](https://www.macports.org/install.php).

The administration command opens a new browser window automatically. Use `command-studio admin --no-browser` to suppress this behaviour.

## Future embedded inference

See [Embedded Go inference]({{ '/ai-embedded/' | relative_url }}) for the proposed server-free provider and specialist model roadmap. Version 0.7.6 provides an experimental opt-in embedded provider. Training remains planned.

Administration now also includes a project-scoped Workflows view. See [Workflows]({{ '/workflows/' | relative_url }}). The AI settings remain global.

Closing the tracked macOS Chromium administration window cancels an active model download and stops the admin server. Other browsers and headless sessions retain manual Ctrl-C shutdown.

## Shared model storage (0.7.13)

The default GGUF directory is $HOME/shared/models/gguf. Set DIR_MODELS_GGUF to an absolute path to override it (or DIR_MODELS_ROOT to override the shared root). The older COMMAND_STUDIO_MODELS_DIR remains supported when DIR_MODELS_GGUF is unset. The admin interface and ai doctor show this directory. New downloads create it automatically. Managed and embedded providers look there first, then at $HOME/shared/models/huggingface/gguf and in the legacy installation models directory. No existing model is moved or deleted automatically.

For Python applications sharing Hugging Face's native cache, add these environment variables to the shell configuration or project .envrc:

```bash
export DIR_MODELS_ROOT="$HOME/shared/models"
export DIR_MODELS_GGUF="$DIR_MODELS_ROOT/gguf"
export DIR_MODELS_HUGGINGFACE="$DIR_MODELS_ROOT/huggingface"
export HF_HOME="$DIR_MODELS_HUGGINGFACE"
export HF_HUB_CACHE="$HF_HOME/hub"
mkdir -p "$HF_HUB_CACHE" "$DIR_MODELS_GGUF"
```

Standalone GGUF files are distinct from the Hugging Face Hub content-addressed cache; setting HF_HOME does not automatically import GGUF files into hub snapshots. Stable Diffusion through Diffusers can use the shared HF cache; standalone checkpoint files can live under $HOME/shared/models/stable-diffusion/checkpoints. Other applications must be configured independently. Settings and runtime executables remain under the existing Command Studio data directory.

To reuse legacy models without copying them, use the built-in fallback. To migrate manually, first stop inference, then copy individual model files without overwriting existing shared weights, verify their checksums, and only then remove the originals if desired.

Use `command-studio ai models --details` to inspect actual model paths, including legacy fallback. `command-studio ai doctor` distinguishes the compiled embedded engine from the saved active provider. Select Embedded Go LLM in admin and save if llama-server is no longer installed.

## Configuration test dialog

In `command-studio admin`, save the settings and click Test saved configuration. A modal streams the actual stages: load saved settings, validate configuration, check model/provider, initialize provider, run inference, validate the empty assignments JSON, release provider, and overall result. Each completed stage shows duration and diagnostic details. Rules-only mode skips model inference. Cancel test aborts the HTTP request and requests cancellation of inference; synchronous embedded model loading may not stop immediately. Close is enabled when the client finishes. Only one configuration test per admin process is allowed. No settings are changed by testing.

## Nuxt UI administration

Installed web builds use a shared Nuxt UI frontend with a navigation tree: AI / Configuration, Models; Workflow / Overview and individual workflows. Terminal-only builds retain the legacy administration page. Workflow editing supports registered commands and new executables with argument arrays, parameter mappings, dependencies and retry/condition settings. Save before testing. Test executes real commands with supplied values and streams terminal output; cancellation requests termination through the existing execution engine. Imported workflows are read-only. Deleting a workflow preserves registered applications and commands. Existing CLI commands can be selected again instead of duplicating their definitions.

## Model prompt playground

AI / Models offers Prompt for installed GGUF models. Enter arbitrary text and run it using the saved embedded or managed llama.cpp provider. The selected model overrides the saved model only for this request. The modal reports five real stages, elapsed durations, overall completed-stage progress, and generated text. Embedded generation reports token count against its token budget; managed HTTP inference has no token-level progress. Cancellation requests stop inference; synchronous model loading may take longer. The classification JSON constraint remains active only for classification, not playground prompts. New embedded builds default to the embedded provider; existing settings are preserved. Installation creates only the application data directory; shared GGUF directories are created on download, and legacy files remain readable.

The Configuration page displays a two-column Name / Value table, with provider-specific rows. Both installation recipes create only the application data directory. Existing provider settings are not overwritten.
