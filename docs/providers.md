---
title: "Parameters and providers"
permalink: /providers/
---

## Reusable parameters
```yaml
parameters:
  engine:
    type: select
    options: [local, remote]
    default: local
  model:
    type: select
    provider: models
    depends_on: [engine]
commands:
  images:
    application: python
    args: ["-c", "import sys; print(sys.argv[1:])", "${params.engine}", "${params.model}"]
    parameters: [{ref: engine}, {ref: model}]
```
Declare dependencies before dependent parameters. References reuse common configuration.

## Provider types

| Type | Settings |
|---|---|
| static | values |
| command | application, args, format, depends_on, ttl |
| file | path, format |
| directory | path |

```yaml
providers:
  books:
    type: static
    values: ["1", "2", "26", "42"]
  models:
    type: command
    application: python
    args: ["-c", "import sys,json; print(json.dumps(['sdxl','flux'] if sys.argv[1]=='local' else ['remote-model']))", "${params.engine}"]
    format: json
    depends_on: [engine]
    ttl: 60
  layouts:
    type: directory
    path: templates
```
JSON choices can be strings or objects:
```json
[{"value":"26","label":"26 – Tai Chi"},{"value":"42","label":"42 – Example"}]
```
TTL is in seconds, 0 disables caching. Provider execution is bounded. Keep providers read-only and trusted.
{% include capture.html file="/assets/screenshots/dependent-dropdown.png" alt="Model choices based on engine" %}

Command providers and native Just selectors have a 30-second execution deadline. They should be read-only and return promptly; generation belongs in commands or workflows.
