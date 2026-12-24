---
title: "options"
permalink: /cli/options/
---

Show the reference for `# @ui` annotations in a justfile.

```bash
command-studio options [--example | --icons]
```

{% include capture.html file="/assets/terminal/cli-options.gif" alt="Icon IDs, sample justfile and annotation reference" %}

Recorded from [docs/tapes/cli-options.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-options.tape) in a temporary project.

## What it does

Prints the supported annotations, parameter attributes, icon IDs and a sample justfile. It does not read or change a project.

Annotations are the older inline format. New projects should keep metadata in `studio.yaml`; [migrate]({{ '/cli/migrate/' | relative_url }}) converts existing annotations. The icon IDs are the same in both formats.

## Options

| Option | Function |
|---|---|
| (none) | Print the complete reference |
| `--example` | Print only the sample justfile |
| `--icons` | Print only the icon IDs |

`--example` and `--icons` cannot be combined.

## Examples

```bash
command-studio options --icons
command-studio options --example > sample.just
```

```text
Supported @ui icon IDs:
terminal, package, hammer, flask-conical, clipboard-check, activity, trash-2, download, upload, tag, monitor, list, settings, square, refresh-cw, archive, play
```
