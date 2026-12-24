---
title: "Installation"
permalink: /installation/
---

## Requirements

Go (module declares 1.27), Just, Node.js and npm compatible with Vite 7, Python 3 for examples. Use versions supported by the host OS. Ruby, Bundler, VHS and Playwright are optional documentation tools.

```bash
git clone https://github.com/r14r/command-studio.git
cd command-studio
go version
just --version
node --version
npm --version
just doctor
just ci
just test-integration
just build
just install
command-studio version
```

The build generates Vite assets in frontend/dist, copies them to src/webui/public and embeds them in dist/command-studio. Go sources live in src/ and module files remain at the repository root. Installation copies only the executable to /usr/local/bin. Node.js and npm are build-time requirements, not runtime requirements. The backend runs natively, not in Docker. SQLite uses a pure-Go driver; Fyne is no longer required.

## Run without installing

```bash
./dist/command-studio serve --root examples/universal --port 8080
```
Open [http://127.0.0.1:8080](http://127.0.0.1:8080). Ctrl-C stops the server.

{% include capture.html file="/assets/terminal/version.gif" alt="Version and CLI help" %}
## Updating
Use git pull --ff-only, then rebuild. Review changes to go.sum and npm lockfiles before committing.
