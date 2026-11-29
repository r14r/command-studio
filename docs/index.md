---
title: "Overview"
permalink: /
---

**Command Studio 0.7.22** is a local browser-based command and workflow studio. It discovers Just recipes and combines them with direct CLI commands, reusable parameters, dynamic dropdowns and multi-step workflows.

| Feature | Example |
|---|---|
| Commands | Test, build, validate |
| Applications | Python, Go, Docker Compose |
| Providers | Books, models, layouts |
| Workflows | Prompts → images → book |
| History | SQLite-backed runs |
| Explorer | Edit project text files |

{% include capture.html file="/assets/screenshots/workflow.png" alt="Workflow with shared parameters and three steps" %}

Start with [Installation]({{ '/installation/' | relative_url }}) or [Quickstart]({{ '/quickstart/' | relative_url }}). GitHub Pages serves this documentation, not the local execution backend. Release verification is still required.

Launch the unified showcase with `just demo` to explore all example workflows and shared command examples.
