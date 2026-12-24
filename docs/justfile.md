---
title: "Just recipes and migration"
permalink: /justfile/
---

## Native recipes
```makefile
# Run a selected test suite.
test suite="all":
    @echo "Testing {% raw %}{{suite}}{% endraw %}"
```
```yaml
version: 3
groups:
  Development: {}
recipes:
  test:
    group: Development
    label: Run tests
    icon: flask-conical
    parameters:
      suite:
        type: select
        default: all
        options: [all, unit, integration]
```
## Dynamic options
```makefile
[private]
options-engines:
    @printf '%s\n' local ollama openai

[positional-arguments]
generate book *options:
    @echo "$1 ${@:2}"
```
```yaml
version: 3
groups:
  Options: {}
  Generation: {}
recipes:
  options-engines:
    group: Options
    hidden: true
  generate:
    group: Generation
    parameters:
      book:
        type: number
        min: "1"
      options:
        type: text
      engine:
        type: select
        source: options-engines
        flag: --engine
```
A virtual parameter maps to a flag through a variadic recipe. Provider recipes output one value per line.
{% include capture.html file="/assets/terminal/options.gif" alt="Dynamic Just options" %}

## Migration and synchronization
```bash
command-studio migrate --root .
command-studio check --root .
command-studio sync --root . --dry-run
command-studio sync --root . --interactive
command-studio sync --root . --prune --strict
```
Preview inline removal with migrate --remove-inline --dry-run; use --remove-inline on a fresh configuration. A backup is created. Migration merges legacy metadata into studio.yaml, rejecting conflicts. Existing version-2 catalogs are backed up before upgrade. Legacy configuration files remain untouched; remove them after validation. Prefer sync for already migrated projects.
{% include capture.html file="/assets/terminal/migration.gif" alt="Migration of a temporary legacy example" %}

## Generate project metadata with ChatGPT

From the Command Studio repository, run:

```bash
just prompt-studio
```

Copy the entire output into the ChatGPT conversation or project that has access to the target repository. The prompt instructs ChatGPT to inspect the actual recipes, create or update the canonical `studio.yaml` configuration, derive appropriate parameter controls and validate the configuration. The current version-3 JSON Schema is appended automatically.

On macOS, copy directly to the clipboard:

```bash
just prompt-studio | pbcopy
```

The command only prints text; it does not call an AI service or modify the target project.
