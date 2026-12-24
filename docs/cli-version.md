---
title: "version"
permalink: /cli/version/
---

Print the installed version.

```bash
command-studio version
command-studio --version
```

{% include capture.html file="/assets/terminal/cli-version.gif" alt="Printing the installed version" %}

Recorded from [docs/tapes/cli-version.tape](https://github.com/r14r/command-studio/blob/main/docs/tapes/cli-version.tape) in a temporary project.

## What it does

Prints the version embedded at build time from the repository's `VERSION` file. A binary built with plain `go build` reports `dev`.

```text
command-studio 0.7.28
```

The command accepts no arguments or options; any extra argument returns exit status 2.
