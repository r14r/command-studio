---
title: "Just recipes and migration"
permalink: /justfile/
---

## Native recipes
```makefile
# Run a selected test suite.
test suite="all":
    @echo "Testing {{suite}}"
```
```yaml
version: 1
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
version: 1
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
just-wizard migrate --root .
just-wizard check --root .
just-wizard sync --root . --dry-run
just-wizard sync --root . --interactive
just-wizard sync --root . --prune --strict
```
Preview inline removal with migrate --remove-inline --dry-run; use --remove-inline on a fresh configuration. A backup is created. An existing canonical file requires --force for migration; prefer sync. Back up both files before destructive operations.
{% include capture.html file="/assets/terminal/migration.gif" alt="Migration of a temporary legacy example" %}
