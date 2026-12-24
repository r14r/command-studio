---
title: "Documentation development"
permalink: /documentation/
---

## Local Jekyll site
The layout is copied from [github-pages-template](https://github.com/r14r/github-pages-template): Minimal Mistakes, left navigation, sticky table of contents and ScrollSpy.

```bash
just docs-build        # build into docs/_site and check it
just docs-serve        # run locally with live reload
just docs-serve 4001   # use another port
just docs-clean        # remove the generated site and caches
```
Open http://127.0.0.1:4000/command-studio/.

## Capture actual browser screenshots
Install Playwright browser dependencies and build the app. The capture script starts isolated servers using example projects copied to temporary directories.
```bash
just docs-screenshots
```
Generated PNGs are written to docs/assets/screenshots/. Inspect them before committing.

## Web UI demo recordings
```bash
just docs-demos
```
The script runs the showcase demos in a browser and writes animated GIFs to docs/assets/demos/. It needs FFmpeg and an existing build. Pass names to record only some of them: `just docs-demos parallel-book`.

## Terminal recordings
Install VHS, ttyd and FFmpeg. Run:
```bash
just docs-vhs
```
Tapes under docs/tapes/ produce GIFs in docs/assets/terminal/. Each command page uses docs/tapes/cli-NAME.tape. These tapes load shared settings from docs/tapes/include/settings.tape and source docs/scripts/demo-env.sh, which creates a temporary project and home directory so that recordings contain no personal paths. To record a single tape:
```bash
vhs docs/tapes/cli-sync.tape
```

## Publish
Run just docs-build after captures. Pushing documentation changes to main runs .github/workflows/pages.yml, which builds and deploys the site. Set the source to GitHub Actions once under Settings → Pages. Capture placeholders are displayed until the actual assets exist. Never publish private logs, credentials or real project data.

To regenerate recordings after a successful application build without reinstalling npm packages or rebuilding Go, use `just docs-vhs-record`. The migration recording calls a shell script so shell quoting is interpreted by Bash rather than the VHS parser. It operates on a temporary copy and removes it afterward.
