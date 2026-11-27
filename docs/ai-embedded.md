---
title: "Embedded Go inference"
permalink: /ai-embedded/
---

## Status and proposed architecture (2026-11-27)

Version 0.7.5 supports managed llama.cpp, Ollama and OpenAI-compatible inference, but does not yet include a native inference engine or trained specialist model. This page is a design proposal, not an available feature.

| Candidate | Approach | Model format |
|---|---|---|
| [goinfer](https://github.com/townsendmerino/goinfer) | Native Go transformer inference | GGUF, Safetensors |
| [go-llama](https://github.com/goccy/go-llama) | llama.cpp translated through WASM into Go | GGUF |
| [gogguf](https://github.com/magomedcoder/gogguf) | Native Go inference | GGUF |
| [golem](https://github.com/ThiraSoft/golem) | Native Go inference | Supported Qwen/Gemma weights |
| [Hugot](https://github.com/knights-analytics/hugot) | Native Go classification and embeddings backend | ONNX |

First evaluate goinfer with both existing Qwen2.5 Instruct Q4_K_M files. Verify a pinned dependency version, minimum Go and OS requirements, CPU-only amd64 build, exact model quantization, tokenizer, chat template, grammar, cancellation and memory cleanup. Do not assume upstream benchmarks apply to macOS Monterey.

![Embedded inference architecture]({{ '/assets/images/ai-embedded.svg' | relative_url }})

The proposed embedded provider implements the existing Generate(context.Context, string) and Close() interface. No inference HTTP server, native GGML library, CGO or Python runtime should be required. Keep external providers optional. Existing models remain in /usr/local/var/command-studio/models. The admin interface should hide irrelevant endpoint/runtime settings for embedded inference.

## Implementation plan

1. Build an isolated CPU-only proof of concept with pinned Go module dependencies.
2. Run Qwen 0.5B and 1.5B against the same reviewed metadata fixtures as llama.cpp. Measure startup, prompt/decode throughput, peak RSS, valid JSON and classification accuracy.
3. Integrate the provider with bounded context/output, cancellation, strict assignment validation and deterministic fallback. Preserve manually configured metadata by default.
4. Add admin provider selection, diagnostics, model compatibility and benchmark controls.
5. Evaluate a pure-Go trained n-gram classifier for known categories, using an LLM for uncertain or novel categories.
6. Consider LoRA fine-tuning only after establishing a baseline. Split the dataset by repository. Keep training separate from inference and review model/data licenses.

Suggested acceptance: CGO_ENABLED=0 on darwin/amd64, no inference subprocess or shared GGML library, offline after download, no invented command IDs, valid structured output or explicit fallback, no changes to executable arguments, and preservation of existing manually configured metadata. Target 90% reviewed group accuracy and 80% subgroup accuracy; these are goals, not measurements.

Proposed commands (not implemented): command-studio ai benchmark, command-studio ai train, command-studio ai test. Existing commands remain command-studio admin, ai doctor, migrate --ai and sync --ai.

The preferred design is goinfer as an in-process provider, subject to compatibility testing. A translated go-llama engine is a fallback candidate. Model weights need not be embedded in the binary.
