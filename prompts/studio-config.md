# Task: Integrate this project with Command Studio

Analyze the current project's repository, especially its justfile (including imported files, modules, recipe comments, parameters and defaults), README, existing CLI commands and configuration files.

Create or update the file `studio.yaml` in the project root (next to the default justfile, if present). This is the unified configuration file used by Command Studio. Preserve any existing universal command definitions and workflows.

## Requirements

1. Inspect the actual recipes and their supported arguments. If available, use `just --dump --dump-format json` and `just --list` to verify them. Do not execute arbitrary build, install, deployment or destructive recipes during discovery.
2. Use schema version 3. Preserve existing valid metadata and native Just behavior. Do not invent recipes, parameters, flags, defaults or choices.
3. Group recipes by their purpose (e.g. Information, Setup, Development, Build, Test, Docker, Application, Deployment, Documentation, Maintenance). Adapt groups to this project rather than using empty groups.
4. Give each user-facing recipe a short label, useful description and appropriate supported icon. Explain side effects and prerequisites where relevant. Hide internal helpers and options providers. Mark destructive recipes with confirm: true, but note that the current web interface starts runs without a confirmation popup.
5. For each actual recipe parameter, choose text, password, number, path, select or checkbox as appropriate. Preserve real defaults and requiredness. Quote string defaults and numeric-looking option values. Use numeric min/max only when the project supports those limits.
6. Prefer select dropdowns when valid choices are known. Use either static options (array of strings) or dynamic source (an existing options-* recipe), never both.
7. For choices that change with project data (books, models, layouts, environments), add small, read-only options-* recipes only if needed. Derive values from the actual source of truth; stdout must contain one nonempty value per line, without logging or ANSI codes. Hide these recipes via patterns. Do not introduce expensive operations or network calls just to populate a dropdown.
8. Virtual parameters with flag: --name are allowed only for a recipe that accepts and forwards a compatible variadic argument and whose underlying CLI actually supports that flag. Do not assume arbitrary flags or native boolean conversion. For checkboxes verify how the CLI accepts true/false.
9. Keep existing execution recipes unchanged unless a narrowly scoped provider or argument-forwarding change is genuinely necessary. Explain such changes. Do not expose secrets in defaults, option sources, logs or examples.
10. Workflows spanning independent commands belong in the workflows mapping of the same studio.yaml. Do not create workflows unless requested.

## Semantic navigation ordering (creation and synchronization)

Determine the natural order of groups and items from the project's actual purpose, documentation, recipe descriptions, dependencies and expected frequency of use. Optimize the sidebar for everyday users, not for the software development lifecycle.

- Put daily working tasks and primary application operations first. Follow with related workflows, data processing, imports/exports, reporting and other operational activities as appropriate.
- Put occasional administration, configuration, setup and maintenance after routine operations.
- Put technical development, testing, application builds, packaging, releases and deployment toward the end. Deployment should normally be last.
- Distinguish application operations such as building a book or generating a PDF from building or deploying the software itself. Classify by purpose, not by command name alone.
- Within each group, arrange items in their natural usage sequence, with common primary actions before optional, diagnostic or destructive actions. Use names as the deterministic fallback when semantic ordering is unclear.
- Where the authoritative schema supports an integer `position` field, assign it to groups and items, starting at 10 and normally increasing by 10. Group positions are global; item positions are relative to their group. Where only the legacy group `order` field is supported, use that field for groups instead. Never emit unsupported keys.
- When synchronizing, preserve existing explicit positions (including zero) and legacy group ordering; fill missing positions and insert new items into available gaps where possible. If no gap exists, preserve existing positions and use a deterministic available position rather than silently renumbering manually configured items.
- Ordering is presentation metadata only; never change command dependencies, arguments or workflow step execution order to achieve sidebar ordering.

## Example structure (illustrative; adapt to real recipes)

```yaml
version: 3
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

## Authoritative unified JSON Schema

The following schema defines the supported configuration keys and icons. Follow it strictly.
