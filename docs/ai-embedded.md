---
title: "Embedded Go inference"
permalink: /ai-embedded/
---

## Status and proposed architecture (2026-11-27)

Version 0.7.6 adds an experimental in-process Go provider using goinfer v0.25.0. It is an opt-in build, not a verified production runtime. No specialist model has been trained.

| Candidate | Approach | Model format |
|---|---|---|
| [goinfer](https://github.com/townsendmerino/goinfer) | Native Go transformer inference | GGUF, Safetensors |
| [go-llama](https://github.com/goccy/go-llama) | llama.cpp translated through WASM into Go | GGUF |
| [gogguf](https://github.com/magomedcoder/gogguf) | Native Go inference | GGUF |
| [golem](https://github.com/ThiraSoft/golem) | Native Go inference | Supported Qwen/Gemma weights |
| [Hugot](https://github.com/knights-analytics/hugot) | Native Go classification and embeddings backend | ONNX |

First evaluate goinfer with both existing Qwen2.5 Instruct Q4_K_M files. Verify a pinned dependency version, minimum Go and OS requirements, CPU-only amd64 build, exact model quantization, tokenizer, chat template, grammar, cancellation and memory cleanup. Do not assume upstream benchmarks apply to macOS Monterey.

![Embedded inference architecture]({{ '/assets/images/ai-embedded.svg' | relative_url }})

The proposed embedded provider implements the existing Generate(context.Context, string) and Close() interface. No inference HTTP server, native GGML library, CGO or Python runtime should be required. Keep external providers optional. Existing models remain in $HOME/shared/models/gguf (the previous huggingface/gguf and legacy installation models remain supported). The admin interface should hide irrelevant endpoint/runtime settings for embedded inference.

## Implementation plan

1. Build an isolated CPU-only proof of concept with pinned Go module dependencies.
2. Run Qwen 0.5B and 1.5B against the same reviewed metadata fixtures as llama.cpp. Measure startup, prompt/decode throughput, peak RSS, valid JSON and classification accuracy.
3. Integrate the provider with bounded context/output, cancellation, strict assignment validation and deterministic fallback. Preserve manually configured metadata by default.
4. Add admin provider selection, diagnostics, model compatibility and benchmark controls.
5. Evaluate a pure-Go trained n-gram classifier for known categories, using an LLM for uncertain or novel categories.
6. Consider LoRA fine-tuning only after establishing a baseline. Split the dataset by repository. Keep training separate from inference and review model/data licenses.

Suggested acceptance: CGO_ENABLED=0 on darwin/amd64, no inference subprocess or shared GGML library, offline after download, no invented command IDs, valid structured output or explicit fallback, no changes to executable arguments, and preservation of existing manually configured metadata. Target 90% reviewed group accuracy and 80% subgroup accuracy; these are goals, not measurements.

Implemented smoke test: command-studio ai test. Benchmark and training commands remain proposals. Existing commands remain command-studio admin, ai doctor, migrate --ai and sync --ai.

The preferred design is goinfer as an in-process provider, subject to compatibility testing. A translated go-llama engine is a fallback candidate. Model weights need not be embedded in the binary.

## Experimental build and first test

goinfer v0.25.0 requires Go 1.27 or newer. The ordinary core build retains its existing Go requirement. The optional build uses generated .embedded.mod and .embedded.sum files, keeping the core module unchanged.

```bash
go version
just ci
just test-ai
just install-ai
command-studio admin
```

Select Embedded Go LLM (experimental), select the existing Qwen2.5 0.5B GGUF model, save and test. The embedded engine uses the CPU and its own thread scheduling. Runtime and endpoint fields are irrelevant. The first model load can create a .giw sidecar in the models directory and take longer than subsequent loads.

```bash
command-studio ai doctor
command-studio ai test
command-studio migrate --ai --dry-run
command-studio sync --ai --regroup --dry-run
```

The implementation renders the model's chat template, constrains generation to an assignments JSON schema and validates the output before reconciliation. Generation has a context deadline and output token budget. Model loading is synchronous and the upstream load API has no context argument, so the generation timeout does not bound loading time. The core build reports an explicit error if embedded inference is selected. Reinstall with just install-ai after an ordinary install if needed.

The adapter uses the pinned upstream example API from [goinfer v0.25.0](https://github.com/townsendmerino/goinfer/tree/v0.25.0/apps/examples/structured). Full build, model inference, performance and Intel Monterey compatibility remain to be verified locally. Quant int4 can transcode the existing GGUF; quality needs evaluation.

Version 0.7.13 fixes the goinfer v0.25.0 chat template pointer type: chat.Detect returns *chat.Template. The embedded build must be verified with just test-ai, not only the ordinary just ci.
