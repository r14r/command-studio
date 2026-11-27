---
title: "CLI reference"
permalink: /cli/
---

```bash
command-studio help
command-studio serve --help
command-studio -r /path/to/project -p 8080
command-studio serve -f examples/justfile
command-studio terminal -r examples/basic
command-studio version
```

| Option | Function |
|---|---|
| -c, --config | Configuration path (default studio.yaml) |
| -f, --file, --justfile | Justfile path |
| -p, --port | Local web port (8080) |
| -r, --root | Project directory (.) |
| -s, --static | External frontend assets |
| -h, --help | Help |

Use a single dash for a one-character option and two dashes for a long option. The help command is an alias for --help. Migration, sync and check use the unified configuration. Use each command's --help for its options.

## Local AI

`command-studio admin` starts administration on port 8081. `command-studio ai status`, `ai doctor` and `ai models` inspect installation settings. Use `migrate --ai`, `sync --ai`, `sync --ai --regroup --dry-run` or `sync --no-ai`. See [AI administration]({{ '/ai/' | relative_url }}).
