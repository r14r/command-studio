---
title: "Workflows"
permalink: /workflows/
---

## Sequential workflow
```yaml
workflows:
  complete-book:
    label: Build complete book
    parameters: [{ref: book}, {ref: engine}, {ref: model}]
    steps:
      - {id: prompts, command: prompts}
      - {id: images, command: images, retry: 1}
      - {id: book, command: build}
```
The previous step is the default dependency. Shared parameters are forwarded by name. Override with step values.
```yaml
- id: render
  command: just:build-book
  values:
    book: "${params.book}"
    layout: advent
```
## Parallel workflow
```yaml
parallel: true
steps:
  - {id: images, command: images}
  - {id: pdf, command: pdf, depends_on: [images]}
  - {id: epub, command: epub, depends_on: [images]}
  - {id: validate, command: validate, depends_on: [pdf, epub]}
```
Ready steps execute in parallel layers. Cycles and unknown dependencies are rejected. A failing layer blocks later layers. Retry counts additional attempts (0–5). A step can use when: "${params.enabled}" where enabled is a checkbox.

## Progress and recovery
```json
{"type":"progress","current":14,"total":24,"message":"Generating images"}
```
Emit JSONL on stdout and flush. Resume requires identical configuration and re-entered values; external executable or source changes are not fully tracked.
{% include capture.html file="/assets/screenshots/workflow.png" alt="Workflow before execution" %}
{% include capture.html file="/assets/screenshots/completed.png" alt="Workflow after execution" %}

## Advanced production pipeline

Run `just demo` to open a twelve-step simulated publishing workflow. No external publication, network calls or production files are involved.

![Advanced workflow dependency graph]({{ '/assets/images/workflow-complex.svg' | relative_url }})

The first three steps are sequential. Writing and illustration run concurrently, followed by editing and image checking. PDF, EPUB and web rendering run concurrently after both checks. Validation joins all three rendering branches. Publishing is optional and disabled by default.

```yaml
- id: render-pdf
  command: "just:render-pdf"
  depends_on: [edit, check-images]
- id: render-epub
  command: "just:render-epub"
  depends_on: [edit, check-images]
- id: render-web
  command: "just:render-web"
  depends_on: [edit, check-images]
- id: validate
  command: "just:validate"
  depends_on: [render-pdf, render-epub, render-web]
- id: publish
  command: "just:publish"
  depends_on: [validate]
  when: "${params.publish}"
```

The scheduler uses layer barriers rather than launching a successor immediately when its own prerequisites finish. Illustration allows one retry. All tasks emit progress events. The entire example is in examples/studio.yaml.

## Create workflows in administration

```bash
command-studio admin --root examples
command-studio admin -r /path/to/project -f justfile
```

Open Workflows and load the project. The editor lists existing workflows and creates new ones without modifying the Justfile. A project must already have studio.yaml (run migrate if necessary).

1. Enter a unique workflow ID and label.
2. Add workflow parameters: text, number, path, checkbox, select or password. Select fields can use comma-separated static choices, a zero-argument options-* Just recipe, or an existing top-level parameter definition.
3. Add command steps from discovered Just recipes or registered commands. Same-name workflow values are forwarded automatically; explicit mappings use literal values or a complete `${params.name}` placeholder.
4. For parallel execution, enable the dependency graph and enter comma-separated step IDs. Retry accepts 0–5 additional attempts. Conditions refer to checkbox names.
5. Save. The server validates command IDs, providers and dependencies, rejects stale revisions, and atomically updates the YAML mappings. Restart the project UI to load the new workflow.

The initial editor creates workflows only; it does not edit/delete existing workflows or create new Just recipes. Dynamic providers are defined in studio.yaml, not inserted into the Justfile. Only zero-argument options-* recipes can be selected as dynamic sources; existing parameter definitions can reference other configured providers.

## Run from the CLI

Use `command-studio --root examples --list` and `command-studio --root examples --run workflow:complete-production --param book=26 --param publish=false`. The same workflow engine is used without a browser.

## Live dependency diagram

Select a workflow to preview its horizontal dependency graph below Execution. Start the workflow to see pending, running, success, failed, cancelled, skipped and blocked task states, with progress and duration. Tasks in the same execution layer occupy the same column. The existing SSE stream updates the graph and detailed step rows together. Long graphs scroll horizontally. History displays the current workflow definition when it still exists; historical topology is not separately persisted.

![Horizontal workflow with parallel tasks]({{ '/assets/images/workflow-execution-horizontal.svg' | relative_url }})

```bash
just demo
```

## Unified showcase

All six runnable pipelines now share one project (`examples/justfile` and `examples/studio.yaml`). Use `just demo` or `command-studio --root examples`. The older demo launch recipes are compatibility aliases to the same showcase; isolated example directories remain test fixtures.

| Workflow | Tasks | Execution |
|---|---:|---|
| complete-book | 3 | Universal Python commands |
| sequential-book | 4 | Sequential, conditional validation |
| parallel-book | 5 | Parallel rendering and join |
| sequential | 4 | Mixed Just and Python |
| parallel | 5 | Mixed parallel rendering |
| complete-production | 12 | Multi-stage parallel production |

Run `command-studio --root examples --list --filter workflow` to inspect the available workflows. All stages simulate work locally; no paid services, deployment or publishing occurs.

The live diagram now uses compact numbered circles and expands only running tasks. Hover or focus a node to inspect its details; completed tasks collapse to status icons. Step numbers remain stable throughout execution and match the detailed list.

Use the diagram's upper-right **Kompakt / Details** selector to switch between numbered circles and full task cards at any time, including during execution.

The Profile menu supports Header, Column and Start parameter layouts. All values are collected before execution. The unified showcase includes `source-pipeline` with a file picker/drop zone and local file inspection; use `just demo` and select File input pipeline.

## Administration editor

Open `cs admin --root examples`, select Workflow / Overview or a workflow in the tree. Create, edit, reorder and delete workflow steps; select a Just recipe or a registered command, or enter a new executable with one argument per line. Use full-argument placeholders such as `${params.book}` and Add / map parameter to expose step inputs. Save and then choose Test saved workflow. This is a real execution, with live terminal output, not a dry run. Imported workflows are read-only; deleting a workflow keeps its command definitions. Reload the project UI to see saved changes.

## Run from the workflow editor

Every saved workflow in Admin includes an Execution card above the editor, with the same graph, numbered step rows, typed parameter inputs, Layout (Header/Column/Start) and Display (Details/Kompakt) controls as the project UI. Run executes the saved definition and streams real run snapshots, including progress, status, duration and output. Cancellation is request-scoped. Save edits before running. Only one workflow operation can execute in the admin process at a time; the project UI is a separate process. Uploads use the same local project storage and limits as the project UI.

In Admin, expand a workflow in the tree to select its Overview or individual step editor. The overview includes the collapsible Execution panel and full workflow editor. Step pages focus on the selected step. Changes are saved as the complete workflow definition.
