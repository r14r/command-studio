---
title: "Documentation development"
permalink: /documentation/
---

## Local Jekyll site
The layout is copied from [github-pages-template](https://github.com/r14r/github-pages-template): Minimal Mistakes, left navigation, sticky table of contents and ScrollSpy.

```bash
just docs-build
just docs-serve
```
Open http://127.0.0.1:4000/command-studio/.

## Capture actual browser screenshots
Install Playwright browser dependencies and build the app. The capture script starts isolated servers using example projects copied to temporary directories.
```bash
just docs-screenshots
```
Generated PNGs are written to docs/assets/screenshots/. Inspect them before committing.

## Terminal recordings
Install VHS, ttyd and FFmpeg. Run:
```bash
just docs-vhs
```
Tapes under docs/tapes/ produce GIFs in docs/assets/terminal/. Recordings use temporary example projects where mutation is necessary.

## Publish
Run just docs-build after captures. GitHub Pages must be configured for a Jekyll deployment; this branch does not change repository Pages settings. Capture placeholders are displayed until the actual assets exist. Never publish private logs, credentials or real project data.

To regenerate recordings after a successful application build without reinstalling npm packages or rebuilding Go, use `just docs-vhs-record`. The migration recording calls a shell script so shell quoting is interpreted by Bash rather than the VHS parser. It operates on a temporary copy and removes it afterward.
