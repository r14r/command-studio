---
title: "Discovery and OpenAPI"
permalink: /discovery/
---

## Discovery modes

| Mode | Contract |
|---|---|
| manual | Explicit YAML commands |
| json, typer, click, argparse, cobra | Structured help JSON |
| generic | Help-only subcommand discovery |
| openapi | JSON/YAML API specification |

```yaml
applications:
  my-cli:
    name: My CLI
    executable: [my-cli]
    discovery: json
    discovery_args: [--help-json]
```
```json
{"commands":[{"name":"build","description":"Build project","args":["build","${params.target}"],"parameters":[{"name":"target","type":"select","options":["dev","prod"]}]}]}
```
The JSON format is Wizard-specific, not a standard feature of these frameworks.

## Generic help
Set discovery: generic to detect command names in conventional Commands sections. Detected entries run subcommand --help rather than guessing arguments.

## OpenAPI
```yaml
applications:
  book-api:
    name: Book API
    discovery: openapi
    openapi: openapi.json
    base_url: http://127.0.0.1:8000
```
Supports common methods, primitive path/query/header parameters, enums and JSON bodies. Authentication, multipart and complex schemas are limited. The backend calls the configured base URL; trust your configuration.
