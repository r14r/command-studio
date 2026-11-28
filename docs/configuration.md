---
title: "Configuration"
permalink: /configuration/
---

Use one file, `studio.yaml`, with schema version 3.

```yaml
version: 3
studio:
  title: My project
groups:
  Development: {}
recipes:
  test:
    group: Development
    label: Run tests
applications:
  python:
    executable: [python3]
commands:
  hello:
    application: python
    args: ["-c", "print('hello')"]
```

The recipes mapping annotates native Just recipes; the commands mapping defines direct CLI or HTTP commands. Workflows reference both, using the just: prefix for Just recipes. Parameters and providers can be reused by universal commands. Defaults and patterns apply to Just recipes. Legacy metadata is only read by migrate. Existing version 2 studio.yaml catalogs remain readable. Optional imports remain supported for advanced projects; they are not required.

## Application title

```yaml
version: 3
studio:
  title: "Content Studio"
```

The header and browser tab use studio.title. If absent or blank, the server uses the project directory name. Migrate and sync now initialize a missing or blank title from the directory name; existing custom titles are preserved. Check does not modify the title. Restart the server after changing the file.
