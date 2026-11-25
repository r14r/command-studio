---
title: "Configuration files"
permalink: /configuration/
---

## Two configuration schemas

| File | Responsibility |
|---|---|
| justfile | Native recipes |
| wizard.justfile.yaml | Just UI metadata, version 1 |
| wizard.yaml | Universal commands and workflows, version 2 |

Alternate Justfiles use wizard.<filename>.yaml. Legacy justfile.wizard remains a fallback. Canonical names take precedence.

## Imports
```yaml
version: 2
imports:
  - wizard.applications.yaml
  - wizard.commands.yaml
  - wizard.parameters.yaml
  - wizard.providers.yaml
  - wizard.workflows.yaml
```
Imported files contain corresponding top-level mappings. Duplicate IDs and nested imports are rejected; paths must stay inside the project.

## Just metadata precedence
Native metadata → legacy inline → defaults → lexical matching patterns → explicit recipe. Some legacy presentation settings are not yet applied in the web UI. Restart to reload configuration.
