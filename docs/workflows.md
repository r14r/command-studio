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
