---
title: "Demos"
permalink: /demos/
---

Every demo is part of one showcase project and is shown twice: in the web UI and in the terminal. Both use the same execution engine. All work is simulated locally; nothing is published. Click a recording to open it in full size.

## Start the showcase

From a source checkout, build and start the web UI with all demos:

```bash
just demo
```

With an installed or already built binary:

```bash
command-studio --root examples
```

```text
Command Studio: http://127.0.0.1:8080
```

Select a demo in the sidebar, set its parameters and click **Run**. Just and Python 3 are required. Run the terminal commands below inside the `examples` directory, or add `--root examples`. Parameters you omit use their default values; required parameters without a default, such as `model`, must be given.

## Basic commands

Three single commands show normal output, errors and dependent parameters:

- **Build demo** (`just:build`) prints colored output and succeeds.
- **Failure demo** (`just:fail`) exits with an error, so you can see how failures are displayed.
- **Dependent dropdowns and checkbox** (`configure`) offers only the models that match the selected engine.

### Web UI

{% include capture.html file="/assets/demos/build.gif" alt="Build demo in the web UI" %}
{% include capture.html file="/assets/demos/fail.gif" alt="Failure demo in the web UI" %}
{% include capture.html file="/assets/demos/configure.gif" alt="Dependent dropdowns in the web UI" %}

### Terminal

```bash
command-studio --run just:build
command-studio --run just:fail
command-studio --run configure -P engine=remote -P model=remote-fast
```

{% include capture.html file="/assets/terminal/demo-commands.gif" alt="Basic commands in the terminal" %}

## File input pipeline

Takes a local file, prints its size and creates a report. Choose or drop a file in the web UI, or pass a path in the terminal.

### Web UI

{% include capture.html file="/assets/demos/source-pipeline.gif" alt="File input pipeline in the web UI" %}

### Terminal

```bash
command-studio --run workflow:source-pipeline -P source=notes.txt
```

{% include capture.html file="/assets/terminal/demo-source-pipeline.gif" alt="File input pipeline in the terminal" %}

## Build complete book

Three Python commands run in sequence: prompts, images and book. The model choices depend on the engine, and the images step may be retried once.

### Web UI

{% include capture.html file="/assets/demos/complete-book.gif" alt="Build complete book in the web UI" %}

### Terminal

```bash
command-studio --run workflow:complete-book -P engine=local -P model=sdxl
```

{% include capture.html file="/assets/terminal/demo-complete-book.gif" alt="Build complete book in the terminal" %}

## Sequential book pipeline

Four Just recipes run one after another and report progress. Validation runs only while the **Validate results** checkbox is enabled.

### Web UI

{% include capture.html file="/assets/demos/sequential-book.gif" alt="Sequential book pipeline in the web UI" %}

### Terminal

```bash
command-studio --run workflow:sequential-book -P book=26
```

{% include capture.html file="/assets/terminal/demo-sequential-book.gif" alt="Sequential book pipeline in the terminal" %}

## Parallel PDF and EPUB pipeline

PDF and EPUB are rendered at the same time once the images are ready. Validation waits for both.

### Web UI

{% include capture.html file="/assets/demos/parallel-book.gif" alt="Parallel PDF and EPUB pipeline in the web UI" %}

### Terminal

```bash
command-studio --run workflow:parallel-book -P book=26
```

{% include capture.html file="/assets/terminal/demo-parallel-book.gif" alt="Parallel PDF and EPUB pipeline in the terminal" %}

## Sequential mixed commands

Combines Just recipes with a direct Python command in one sequence.

### Web UI

{% include capture.html file="/assets/demos/sequential.gif" alt="Sequential mixed commands in the web UI" %}

### Terminal

```bash
command-studio --run workflow:sequential
```

{% include capture.html file="/assets/terminal/demo-sequential.gif" alt="Sequential mixed commands in the terminal" %}

## Parallel rendering and join

Combines parallel Just recipes with a Python report that waits for both renderers.

### Web UI

{% include capture.html file="/assets/demos/parallel.gif" alt="Parallel rendering and join in the web UI" %}

### Terminal

```bash
command-studio --run workflow:parallel
```

{% include capture.html file="/assets/terminal/demo-parallel.gif" alt="Parallel rendering and join in the terminal" %}

## Complete production pipeline

Twelve steps with several parallel stages. The publish step is skipped unless **Simulate publishing** is enabled.

### Web UI

{% include capture.html file="/assets/demos/complete-production.gif" alt="Complete production pipeline in the web UI" %}

### Terminal

```bash
command-studio --run workflow:complete-production -P book=26 -P publish=false
```

{% include capture.html file="/assets/terminal/demo-complete-production.gif" alt="Complete production pipeline in the terminal" %}
