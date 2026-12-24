---
title: "--prompt"
permalink: /cli/prompt/
---

Print a ready-made prompt that lets an AI assistant create or update `studio.yaml` for a project.

```bash
command-studio --prompt
```

{% include capture.html file="/assets/terminal/cli-prompt.gif" alt="Printing and saving the integration prompt" %}

Recorded from [docs/tapes/cli-prompt.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-prompt.tape) in a temporary project.

## What it does

Writes the instructions and the complete JSON Schema for configuration version 3 as Markdown to standard output. It needs no project, model, network connection or running server, and it changes nothing.

It cannot be combined with `--list`, `--filter`, `--run` or `--param`.

## Examples

```bash
# macOS: copy to the clipboard
command-studio --prompt | pbcopy

# Save as a file
command-studio --prompt > studio-prompt.md
```

Give the prompt to an assistant that can read the target repository. Then validate its result:

```bash
command-studio check --root /path/to/project
```
