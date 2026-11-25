---
title: "Book production pipeline"
permalink: /book-pipeline/
---

## Runnable demo
```bash
just build-web
./dist/just-wizard-terminal serve --root examples/universal --port 8080
```
Choose Build complete book (demo). Set book 26, engine local and model sdxl. Click Run. The three Python commands simulate prompt generation, images and book building.
{% include capture.html file="/assets/screenshots/workflow.png" alt="Book pipeline parameters" %}
{% include capture.html file="/assets/screenshots/completed.png" alt="Book pipeline output" %}

## Integrating real tools
```yaml
applications:
  bookbuilder:
    name: BookBuilder
    executable: [python3, -m, bookbuilder]
commands:
  render:
    application: bookbuilder
    args: [build, "${params.book}", --layout, "${params.layout}"]
    parameters: [{ref: book}, {ref: layout}]
```
This is an illustrative signature, not a verified BookBuilder command. Adapt to the actual help output. Each step should be independently executable and safe to retry. Store generated artifacts in the project.
