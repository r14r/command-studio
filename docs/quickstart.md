---
title: "Quickstart"
permalink: /quickstart/
---

## Just example
```bash
just build-web
./dist/command-studio serve --root examples/basic --port 8080
```
Expand the Development group if needed, then select the test recipe and suite, click Run. Execution starts immediately without a confirmation dialog.
{% include capture.html file="/assets/screenshots/just-command.png" alt="Just recipe with test-suite dropdown" %}

## Direct commands and workflows
Stop the server and launch:
```bash
./dist/command-studio serve --root examples/universal --port 8080
```
Choose Build complete book (demo), book 26, engine local, model sdxl. Click Run. The demo prints messages instead of producing real files.
{% include capture.html file="/assets/screenshots/completed.png" alt="Completed demonstration workflow" %}
Open History to inspect the result or Explorer to inspect studio.yaml. Restart after changing configuration.

## Dedicated demo launchers

```bash
just demo-basic
just demo-workflow 8081
just demo-parameter 8082
```
Each starts a server in the foreground; use separate terminals for concurrent demos. Open the printed loopback URL. The workflow and parameter projects require Python 3 and simulate work without external services.
