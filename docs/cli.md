---
title: "CLI reference"
permalink: /cli/
---

## Launcher
```bash
command-studio --root /path/to/project --port 8080
command-studio serve -f examples/justfile --port 8080
command-studio terminal --root examples/basic
command-studio version
```

| Command | Function |
|---|---|
| serve | Local web server |
| terminal | Legacy terminal UI |
| migrate | Export or migrate Just metadata |
| sync | Reconcile recipes and parameters |
| check | Check sidecar without writing |
| options | Legacy metadata reference |
| version / --version | Build version |

## Flags
Serve supports --root, --justfile/-f, --config, --port, --static. Migration commands support --root, --justfile/-f, --config, --debug and --dry-run; migrate additionally supports --force, --backup, --remove-inline. Sync supports --interactive, --prune, --strict. Workflow execution is currently through the web API rather than a dedicated workflow CLI.
