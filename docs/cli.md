---
title: "CLI reference"
permalink: /cli/
---

## Commands

Every command has its own page with a description, options, examples and a terminal recording.

| Command | Purpose |
|---|---|
| [`serve`]({{ '/cli/serve/' | relative_url }}) | Start the local web Studio (default command) |
| [`--list`]({{ '/cli/list/' | relative_url }}) | List commands and workflows |
| [`--run`]({{ '/cli/run/' | relative_url }}) | Execute a command or workflow without a browser |
| [`terminal`]({{ '/cli/terminal/' | relative_url }}) | Run recipes through terminal menus |
| [`migrate`]({{ '/cli/migrate/' | relative_url }}) | Create studio.yaml or convert older metadata |
| [`sync`]({{ '/cli/sync/' | relative_url }}) | Add new recipes and parameters to studio.yaml |
| [`check`]({{ '/cli/check/' | relative_url }}) | Validate the configuration, for example in CI |
| [`--prompt`]({{ '/cli/prompt/' | relative_url }}) | Print the AI integration prompt and schema |
| [`admin`]({{ '/cli/admin/' | relative_url }}) | Manage AI settings, models and workflows |
| [`ai`]({{ '/cli/ai/' | relative_url }}) | Inspect and test the local AI configuration |
| [`options`]({{ '/cli/options/' | relative_url }}) | Show the annotation and icon reference |
| [`version`]({{ '/cli/version/' | relative_url }}) | Print the installed version |
| [`help`]({{ '/cli/help/' | relative_url }}) | Show general or command-specific help |

`--list`, `--run` and `--prompt` are options of the default command that replace starting the server.

## Common usage

```bash
command-studio help
command-studio serve --help
command-studio --root /path/to/project -p 8080
command-studio serve -f examples/justfile
command-studio terminal -r examples/basic
command-studio version
```

| Option | Function |
|---|---|
| -c, --config | Configuration path (default studio.yaml) |
| -f, --file, --justfile | Justfile path |
| -p, --port | Local web port (8080) |
| --root | Project directory (.) |
| -l, --list | List commands and workflows |
| --filter command or workflow | Restrict list to the selected type |
| -r, --run | Execute a numbered target or slug |
| -s, --static | External frontend assets |
| --no-browser | Disable automatic browser window (serve and admin) |
| -h, --help | Help |

Use a single dash for a one-character option and two dashes for a long option. The help command is an alias for --help. Migration, sync and check use the unified configuration. Use each command's --help for its options.

## Local AI

`command-studio admin` starts administration on port 8081. `command-studio ai status`, `ai doctor` and `ai models` inspect installation settings. Use `migrate --ai`, `sync --ai`, `sync --ai --regroup --dry-run` or `sync --no-ai`. See [AI administration]({{ '/ai/' | relative_url }}).

## Browser windows

Starting command-studio or command-studio admin automatically opens a new browser window after the local port is bound. On macOS, Chrome is preferred when installed, followed by Chromium, Edge, Brave, Firefox and Safari. Linux and Windows use supported installed browsers with explicit new-window arguments. No generic URL opener is used, because it may open a tab instead.

```bash
command-studio
command-studio admin
command-studio --root examples/basic -p 9090
command-studio serve --no-browser
command-studio admin --no-browser
```

Headless and SSH sessions can use --no-browser. If a browser cannot be launched, the server remains running and prints its URL. Browser window handling ultimately depends on the installed browser. On macOS Chromium browsers, closing the window opened by Command Studio stops the server. Unsupported browsers or unavailable automation retain manual Ctrl-C shutdown.

`command-studio ai test` performs a model load and structured inference smoke test and prints timings. The optional embedded provider is built with `just install-ai` (Go 1.27+).

## Project administration and browser windows

```bash
command-studio admin -r /path/to/project
command-studio admin -r examples -f justfile
command-studio admin --no-browser
```

Admin uses the current directory unless --root is supplied. The Workflows view edits that project's studio.yaml. AI settings remain installation-wide. Both project UI and admin request a new browser window after binding; macOS Chromium browsers use AppleScript to explicitly create a window, with a new-window CLI fallback. macOS may request Automation permission.

## Headless command and workflow execution

```bash
command-studio -l
command-studio --list
command-studio --list --filter command
command-studio --list --filter workflow
command-studio -r 3
command-studio --run build
command-studio --run just:build
command-studio --run workflow:complete-production --root examples -P book=26 -P publish=false
```

The list includes deterministic one-based numbers, a TYPE column (command or workflow), qualified slugs and descriptions. Filtering requires --list and preserves the original numbers, so --run NUMBER selects the same target as in the unfiltered list. Unsupported filters return an error. Commands are sorted by group and ID, then workflows by ID. Numbers may change after configuration edits. Use qualified slugs for automation or when a bare name is ambiguous.

The short option -r now means --run in the default/serve CLI. Use --root for project selection. Subcommands such as admin, migrate and sync retain their own -r root alias. Repeat --param or -P with name=value pairs. Explicit CLI execution is treated as confirmation; no interactive prompt or browser is opened. Existing execution logic handles workflow layers, retries, conditions, providers, logs and history. Ctrl-C cancels execution. Failed runs exit nonzero. Commands and workflows are trusted local configuration.

## Browser window lifecycle

Both `command-studio` and `command-studio admin` track the exact window ID when launched through AppleScript on macOS (Chrome, Chromium, Edge or Brave). Closing that window triggers shutdown after two consecutive one-second checks; refreshing or navigating does not count as closure. Other browser windows are not monitored or closed. Active owned workflows and model downloads are cancelled before shutdown. Detached processes and external services are not guaranteed to stop.

```bash
command-studio
command-studio admin
command-studio --no-browser
command-studio admin --no-browser
```

Allow macOS Automation access when prompted. If window tracking is unavailable, the application prints a warning and continues running until Ctrl-C. Headless mode never tracks a window. Linux, Windows, Safari and Firefox retain manual shutdown in this version. No heartbeat timeout is used to infer closure.

## Model details

`command-studio ai models --details` prints each catalog model's resolved path, shared or legacy storage, repository and installed size. For absent models it prints the intended shared download path. The default listing stays compact. `command-studio ai doctor` also shows the configured provider and whether AI is enabled. A compiled embedded engine does not automatically change saved provider settings; select Embedded Go LLM in admin and save to avoid needing llama-server.

Launch all runnable demos with `just demo` or `command-studio --root examples`. Use `--list --filter workflow` to select one of six workflows.

Installation creates only /usr/local/var/command-studio. GGUF downloads use DIR_MODELS_GGUF (default $HOME/shared/models/gguf); legacy model and runtime directories are not removed.
