# Command Studio

A local Go backend and embedded Vue 3 / Nuxt UI frontend for Just recipes, native CLI commands and workflows. Only run trusted project configurations.

[![Parallel PDF and EPUB workflow running in the Command Studio web UI](docs/assets/demos/parallel-book.gif)](https://r14r.github.io/command-studio/demos/)

See all [demos](https://r14r.github.io/command-studio/demos/) and the [documentation](https://r14r.github.io/command-studio/).

## Getting started

```sh
just ci
just build
just install
command-studio help
command-studio serve --help
command-studio --root /path/to/project --port 8080
```

All configuration lives in **studio.yaml**, schema version 3. Just metadata uses recipes, groups, defaults and patterns; universal commands use applications, commands, parameters, providers and workflows. See the [examples](examples/README.md).

## Integrate another project with ChatGPT

Print the complete integration prompt including the authoritative JSON Schema:

```sh
command-studio --prompt
# macOS: copy directly to clipboard
command-studio --prompt | pbcopy
# Or save a standalone Markdown file
command-studio --prompt > studio-integration-prompt.md
```

Paste the prompt into a ChatGPT session with access to the target repository. It instructs the assistant to inspect the actual commands and create or synchronize studio.yaml, including semantic navigation ordering. The prompt requires no project discovery, model, network connection or running server. From this source checkout, `just prompt-studio` prints the same prompt.

## Migration and synchronization

```sh
command-studio migrate --root /path/to/project --dry-run
command-studio migrate --root /path/to/project
command-studio sync --root /path/to/project
command-studio check --root /path/to/project
```

Legacy sidecars are only read by migrate, never by the normal launcher. Originals are retained; remove them after checking the unified configuration. Close running applications before migration. Use --remove-inline to remove old annotations with a Justfile backup.

## Local AI

Use `just install-ai` to install the integrated Go inference variant. Run `command-studio admin` to configure HuggingFace LLM, Ollama or a local OpenAI-compatible provider, manage models and test inference. GGUF weights default to `$HOME/shared/models/gguf`.

```sh
just shared-models-show
just shared-models-init
command-studio ai doctor
command-studio ai models --details
```

See [AI administration](docs/ai.md) for directory overrides, downloads and compatibility.

## CLI and examples

```sh
command-studio --list
command-studio --run <number-or-slug>
just demo
```

Use --root to select a project and repeat --param name=value to pass parameters. The unified showcase includes individual commands, parameter providers and sequential and parallel workflows.

## Source structure

Go sources live in src/; the main entry point is src/cmd/command-studio. The frontend is in frontend/, the integration prompt in prompts/, and the authoritative schema in schemas/. VERSION is the release version. Node is needed at build time only.

History lives in .studio/state/history.sqlite (existing legacy history remains readable). Logs may contain sensitive output. The server binds to loopback.

Documentation: [docs](docs/), `just docs-build`, `just docs-serve`.

## Documentation screenshots

Run `just docs-screenshots`. On macOS Monterey or older, the script tries installed Chromium-based browsers instead of downloading unsupported Playwright Chromium. To select a specific browser on any platform:

```sh
PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" just docs-screenshots
```

A compatible browser must already be installed on Monterey. Playwright compatibility with older system browsers is not guaranteed. On supported platforms the bundled browser is installed if missing.

If screenshot automation fails after the browser starts, inspect `dist/docs-screenshot-debug/` for the page screenshot, HTML, visible text and browser/API errors. To rerun against an existing build, use `node docs/scripts/screenshots.mjs`.
