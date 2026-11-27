# Task: Integrate this project with Command Studio

Analyze the current project's repository, especially its justfile (including imported files, modules, recipe comments, parameters and defaults), README, existing CLI commands and configuration files.

Create or update the file `studio.justfile.yaml` next to the project's default justfile. This is the canonical filename used by Command Studio 0.5.x; do not create legacy `wizard.justfile.yaml`, `justfile.wizard.yaml` or `justfile.wizard`.

## Requirements

1. Inspect the actual recipes and their supported arguments. If available, use `just --dump --dump-format json` and `just --list` to verify them. Do not execute arbitrary build, install, deployment or destructive recipes during discovery.
2. Use schema version 1. Preserve existing valid metadata and native Just behavior. Do not invent recipes, parameters, flags, defaults or choices.
3. Group recipes by their purpose (e.g. Information, Setup, Development, Build, Test, Docker, Application, Deployment, Documentation, Maintenance). Adapt groups to this project rather than using empty groups.
4. Give each user-facing recipe a short label, useful description and appropriate supported icon. Explain side effects and prerequisites where relevant. Hide internal helpers and options providers. Mark destructive recipes with confirm: true, but note that the current web interface starts runs without a confirmation popup.
5. For each actual recipe parameter, choose text, password, number, path, select or checkbox as appropriate. Preserve real defaults and requiredness. Quote string defaults and numeric-looking option values. Use numeric min/max only when the project supports those limits.
6. Prefer select dropdowns when valid choices are known. Use either static options (array of strings) or dynamic source (an existing options-* recipe), never both.
7. For choices that change with project data (books, models, layouts, environments), add small, read-only options-* recipes only if needed. Derive values from the actual source of truth; stdout must contain one nonempty value per line, without logging or ANSI codes. Hide these recipes via patterns. Do not introduce expensive operations or network calls just to populate a dropdown.
8. Virtual parameters with flag: --name are allowed only for a recipe that accepts and forwards a compatible variadic argument and whose underlying CLI actually supports that flag. Do not assume arbitrary flags or native boolean conversion. For checkboxes verify how the CLI accepts true/false.
9. Keep existing execution recipes unchanged unless a narrowly scoped provider or argument-forwarding change is genuinely necessary. Explain such changes. Do not expose secrets in defaults, option sources, logs or examples.
10. Workflows spanning independent commands belong in a separate version-2 studio.yaml, not in this version-1 sidecar. Do not create workflows unless requested.

## Example structure (illustrative; adapt to real recipes)

```yaml
version: 1
studio:
  title: "Project name"
  theme: system
groups:
  Development: {}
  Generation: {}
patterns:
  "options-*":
    hidden: true
recipes:
  test:
    group: Development
    label: Run tests
    description: Run the selected test suite.
    icon: flask-conical
    parameters:
      suite:
        type: select
        label: Test suite
        options: [all, unit, integration]
        default: all
  generate:
    group: Generation
    label: Generate content
    description: Generate content for the selected book.
    icon: hammer
    parameters:
      book:
        type: select
        label: Book
        source: options-books
        required: true
```

The example assumes test and generate recipes with the corresponding parameters and an options-books provider. Do not copy these names into unrelated projects.

## Validation and delivery

- Validate the YAML against the exact JSON Schema appended below.
- Check every configured recipe and parameter against the actual Justfile.
- Run `just --dump --dump-format json` to verify syntax if the Just executable is available.
- Run `command-studio check --root .` if Command Studio is installed. Optionally inspect `command-studio sync --root . --dry-run` without modifying configuration.
- Test newly created read-only option providers where possible.
- Save the finished file in the project repository (if you have write access); otherwise provide the complete file ready to copy. Report any changed Just recipes, validation results, and remaining assumptions. Do not claim tests were run if they were unavailable.

## Authoritative version-1 JSON Schema

The following schema defines the supported configuration keys and icons. Follow it strictly.
