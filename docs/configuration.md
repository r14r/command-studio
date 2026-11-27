---
title: "Configuration files"
permalink: /configuration/
---

## Two configuration schemas

| File | Responsibility |
|---|---|
| justfile | Native recipes |
| studio.justfile.yaml | Just UI metadata, version 1 |
| studio.yaml | Universal commands and workflows, version 2 |

Alternate Justfiles use studio.<filename>.yaml. Legacy justfile.studio remains a fallback. Canonical names take precedence.

## Imports
```yaml
version: 2
imports:
  - studio.applications.yaml
  - studio.commands.yaml
  - studio.parameters.yaml
  - studio.providers.yaml
  - studio.workflows.yaml
```
Imported files contain corresponding top-level mappings. Duplicate IDs and nested imports are rejected; paths must stay inside the project.

## Just metadata precedence
Native metadata → legacy inline → defaults → lexical matching patterns → explicit recipe. Some legacy presentation settings are not yet applied in the web UI. Restart to reload configuration.
