---
title: "Applications and commands"
permalink: /commands/
---

## Direct CLI
```yaml
version: 2
applications:
  python:
    name: Python
    executable: [python3]
commands:
  greet:
    application: python
    label: Greet
    description: Print a greeting
    group: Examples
    args: ["-c", "import sys; print('Hello', sys.argv[1])", "${params.name}"]
    parameters:
      - name: name
        type: select
        options: [World, Studio]
        default: World
```
Arguments are passed as arrays without implicit shell execution. Parameter substitution occupies one whole argument. Optional arguments are not automatically omitted.

## Docker Compose
```yaml
applications:
  docker:
    name: Docker Compose
    executable: [docker, compose]
commands:
  containers:
    application: docker
    label: List containers
    args: [ps]
  logs:
    application: docker
    args: [logs, --tail, "${params.lines}"]
    parameters:
      - name: lines
        type: number
        default: "100"
```
Place these mappings in version-2 studio.yaml or an imported fragment. Use a project with compose.yaml.

## IDs
Just IDs are just:<recipe>; explicit commands use map keys; discovered commands use <application>:<command>. Workflows reference IDs.
