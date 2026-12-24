---
title: "Overview"
permalink: /
---

**Command Studio 0.7.28** is a local browser-based command and workflow studio. It discovers Just recipes and combines them with direct CLI commands, reusable parameters, dynamic dropdowns and multi-step workflows.

| Feature | Example |
|---|---|
| Commands | Test, build, validate |
| Applications | Python, Go, Docker Compose |
| Providers | Books, models, layouts |
| Workflows | Prompts → images → book |
| History | SQLite-backed runs |
| Explorer | Edit project text files |

{% include capture.html file="/assets/screenshots/workflow.png" alt="Workflow with shared parameters and three steps" %}

Start with [Installation]({{ '/installation/' | relative_url }}) or [Quickstart]({{ '/quickstart/' | relative_url }}). GitHub Pages serves this documentation, not the local execution backend. Release verification is still required.

## Commands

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

## How it works

1. **Discover**: Command Studio reads the recipes of a project's justfile and the commands defined in `studio.yaml`.
2. **Describe**: `migrate` and `sync` maintain labels, groups, parameters and choices in `studio.yaml`.
3. **Run**: start the same commands and workflows from the browser, the terminal menus or a script.

{% include capture.html file="/assets/terminal/cli-run.gif" alt="Running a command and a parallel workflow in the terminal" %}

## Showcase

{% include capture.html file="/assets/demos/complete-production.gif" alt="Twelve-step workflow running in the web UI" %}

Launch the unified showcase with `just demo`, or watch every example in the web UI and terminal under [Demos]({{ '/demos/' | relative_url }}).
