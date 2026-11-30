---
title: "Local AI administration"
permalink: /ai/
---

## Setup

Install the local Go inference engine with `just install-ai` and open `command-studio admin`. Select HuggingFace LLM under AI / Configuration / Provider. Models are downloaded from public Hugging Face repositories and executed locally; no hosted inference API is used.

Under Configuration / Models, add a model, select the provider, search Hugging Face, choose a GGUF file, save and download it in Available GGUF downloads. Test model compatibility before activation. Public ungated Q4_K_M single-file models are shown; the search is limited to 20 repositories per request. Downloads retain the existing 4 GiB limit and SHA-256 verification. Check upstream licenses.

Ollama and OpenAI-compatible endpoints remain local-only. Rules mode requires no model. Existing managed-runtime profiles are migrated to HuggingFace LLM when loaded; weights are retained. Builds without the Go inference engine default to rules.

## Shared model storage

All model directories default to `$HOME/shared/models`. An explicit absolute `DIR_MODELS_*` environment variable overrides its default. `DIR_MODELS_HF_HUB` defaults to the hub subdirectory of the resolved Hugging Face directory.

| Variable | Default relative to model root |
| --- | --- |
| DIR_MODELS_STABLE_DIFFUSION | stable-diffusion |
| DIR_MODELS_HUGGINGFACE | huggingface |
| DIR_MODELS_HF_HUB | huggingface/hub |
| DIR_MODELS_OLLAMA | ollama |
| DIR_MODELS_GGUF | gguf |
| DIR_MODELS_FLUX | flux |
| DIR_MODELS_Z_IMAGE | z-image |
| DIR_MODELS_CACHE | cache |

Command Studio downloads, discovers and opens GGUF weights exclusively in the resolved GGUF directory. Legacy installation and huggingface/gguf paths are no longer searched, and COMMAND_STUDIO_MODELS_DIR is no longer used. Existing files are not moved or deleted. Copy needed weights to the canonical directory before running inference. Settings remain in the application data directory.


Run `just shared-models-show` to print resolved directories and existence status. Run `just shared-models-init` to create missing directories without sudo. Both recipes use the same Go resolver as inference and do not download or move weights.

## Configuration test dialog

In `command-studio admin`, save the settings and click Test saved configuration. A modal streams the actual stages: load saved settings, validate configuration, check model/provider, initialize provider, run inference, validate the empty assignments JSON, release provider, and overall result. Each completed stage shows duration and diagnostic details. Rules-only mode skips model inference. Cancel test aborts the HTTP request and requests cancellation of inference; synchronous embedded model loading may not stop immediately. Close is enabled when the client finishes. Only one configuration test per admin process is allowed. No settings are changed by testing.

## Nuxt UI administration

Installed web builds use a shared Nuxt UI frontend with a navigation tree: AI / Configuration, Models; Workflow / Overview and individual workflows. Terminal-only builds retain the legacy administration page. Workflow editing supports registered commands and new executables with argument arrays, parameter mappings, dependencies and retry/condition settings. Save before testing. Test executes real commands with supplied values and streams terminal output; cancellation requests termination through the existing execution engine. Imported workflows are read-only. Deleting a workflow preserves registered applications and commands. Existing CLI commands can be selected again instead of duplicating their definitions.

## Model prompt playground

AI / Models offers Prompt for installed GGUF models. Enter arbitrary text and run it using the saved HuggingFace LLM provider. The selected model overrides the saved model only for this request. The modal reports five real stages, elapsed durations, overall completed-stage progress, and generated text. Embedded generation reports token count against its token budget; . Cancellation requests stop inference; synchronous model loading may take longer. The classification JSON constraint remains active only for classification, not playground prompts. New embedded builds default to HuggingFace LLM; existing settings are preserved. Installation creates only the application data directory; shared GGUF directories are created on download.

The Configuration page displays a two-column Name / Value table, with provider-specific rows. Both installation recipes create only the application data directory. Existing provider settings are not overwritten.
