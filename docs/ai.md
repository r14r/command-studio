---
title: "Local AI administration"
permalink: /ai/
---

## Setup

Install the local Go inference engine with `just install-ai` and open `command-studio admin`. Select HuggingFace LLM under AI / Configuration / Provider. Models are downloaded from public Hugging Face repositories and executed locally; no hosted inference API is used.

Under Configuration / Models, add a model, select the provider, search Hugging Face, choose a GGUF file, save and download it in Available GGUF downloads. Test model compatibility before activation. Public ungated Q4_K_M single-file models are shown; the search is limited to 20 repositories per request. Downloads retain the existing 4 GiB limit and SHA-256 verification. Check upstream licenses.

Ollama and OpenAI-compatible endpoints remain local-only. Rules mode requires no model. Existing managed-runtime profiles are migrated to HuggingFace LLM when loaded; weights are retained. Builds without the Go inference engine default to rules.

## Shared model storage (0.7.13)

The default GGUF directory is $HOME/shared/models/gguf. Set DIR_MODELS_GGUF to an absolute path to override it (or DIR_MODELS_ROOT to override the shared root). The older COMMAND_STUDIO_MODELS_DIR remains supported when DIR_MODELS_GGUF is unset. The admin interface and ai doctor show this directory. New downloads create it automatically. HuggingFace LLM look there first, then at $HOME/shared/models/huggingface/gguf and in the legacy installation models directory. No existing model is moved or deleted automatically.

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

Use `command-studio ai models --details` to inspect actual model paths, including legacy fallback. `command-studio ai doctor` distinguishes the compiled embedded engine from the saved active provider. Select HuggingFace LLM in admin and save.

## Configuration test dialog

In `command-studio admin`, save the settings and click Test saved configuration. A modal streams the actual stages: load saved settings, validate configuration, check model/provider, initialize provider, run inference, validate the empty assignments JSON, release provider, and overall result. Each completed stage shows duration and diagnostic details. Rules-only mode skips model inference. Cancel test aborts the HTTP request and requests cancellation of inference; synchronous embedded model loading may not stop immediately. Close is enabled when the client finishes. Only one configuration test per admin process is allowed. No settings are changed by testing.

## Nuxt UI administration

Installed web builds use a shared Nuxt UI frontend with a navigation tree: AI / Configuration, Models; Workflow / Overview and individual workflows. Terminal-only builds retain the legacy administration page. Workflow editing supports registered commands and new executables with argument arrays, parameter mappings, dependencies and retry/condition settings. Save before testing. Test executes real commands with supplied values and streams terminal output; cancellation requests termination through the existing execution engine. Imported workflows are read-only. Deleting a workflow preserves registered applications and commands. Existing CLI commands can be selected again instead of duplicating their definitions.

## Model prompt playground

AI / Models offers Prompt for installed GGUF models. Enter arbitrary text and run it using the saved HuggingFace LLM provider. The selected model overrides the saved model only for this request. The modal reports five real stages, elapsed durations, overall completed-stage progress, and generated text. Embedded generation reports token count against its token budget; . Cancellation requests stop inference; synchronous model loading may take longer. The classification JSON constraint remains active only for classification, not playground prompts. New embedded builds default to HuggingFace LLM; existing settings are preserved. Installation creates only the application data directory; shared GGUF directories are created on download, and legacy files remain readable.

The Configuration page displays a two-column Name / Value table, with provider-specific rows. Both installation recipes create only the application data directory. Existing provider settings are not overwritten.
