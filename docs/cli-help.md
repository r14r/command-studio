---
title: "help"
permalink: /cli/help/
---

Show general help or the options of one command.

```bash
command-studio help [COMMAND]
command-studio COMMAND --help
```

{% include capture.html file="/assets/terminal/cli-help.gif" alt="General help and help for a single command" %}

Recorded from [docs/tapes/cli-help.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-help.tape) in a temporary project.

## What it does

Without an argument, prints all commands followed by the options of the default command, [serve]({{ '/cli/serve/' | relative_url }}). With a command name, prints that command's options. `-h` and `--help` are equivalent. [version]({{ '/cli/version/' | relative_url }}) has no help of its own.

## Examples

```bash
command-studio help
command-studio help sync
command-studio ai models --help
```

```text
Usage: command-studio options [options]

Options:
  --example                       print a sample Justfile
  --icons                         list supported icon IDs
  -h, --help                      Show help
```
