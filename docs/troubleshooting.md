---
title: "Troubleshooting and security"
permalink: /troubleshooting/
---

## Build failures
Run just doctor, go mod tidy, just ci and just test-integration. Node and Go releases must support the host OS. A missing web index means just build-web has not completed.

## Missing dropdown options
Run the options-* recipe directly. Check stdout, provider format, dependencies and configured IDs. Avoid extraneous logging on provider stdout.

## Invalid configuration
Use command-studio check for the unified configuration and inspect server startup errors for studio.yaml. Restart after edits.

## Resume rejected
Re-enter identical parameter values. Older imported JSON history cannot reliably resume. External program or file changes are not fully fingerprinted.

## Security
Bind only to loopback; never expose this backend publicly. Run only trusted project configurations, because commands and providers execute as the host user. Run starts without a confirmation popup, so inspect destructive commands before clicking. Logs may contain sensitive output; do not publish actual project history. Explorer revision checking is not a transactional filesystem lock.

## llama-server aborts before loading a model

If dyld reports a missing libggml.0.dylib, repair Homebrew linkage or build an independent CPU runtime. See [AI administration]({{ '/ai/' | relative_url }}) for diagnostics and recovery commands.

## Dynamic selector timeout

On slower machines, concurrent Go package tests can delay launching even a small shell fixture. The default selector and command-provider timeout is now 30 seconds instead of 8. This does not retry or rerun a recipe automatically. Timeout errors include the selector name and deadline. To distinguish transient load from a broken provider, run:

```bash
go test ./src/cmd/command-studio -run '^TestDynamicSourceExecution$' -count=1 -v
go test -p 1 ./...
just ci
```

For a real project's selector, inspect stdout and runtime:

```bash
time just options-books-by-nr
command-studio --debug --no-browser
```

Selectors must finish promptly and print one choice per line. The timeout remains bounded; long-running selectors should be optimized rather than used as generation jobs. On Unix, command-provider cancellation terminates the local process group. The original CI log establishes a timeout, not its underlying cause.

## Admin server compile error (0.7.11)

If go vet reports `cannot use s (variable of struct type http.Server) as *http.Server value in argument to browser.ServeWindow`, update to 0.7.12. The admin server now passes its address (`&s`) to the browser lifecycle manager. Run `just ci` before reinstalling.

## Embedded build: chat.Template pointer

If `just build-ai` reports `cannot use tmpl (variable of type *chat.Template) as chat.Template value in struct literal`, update to 0.7.13. The embedded provider now stores `*chat.Template` as returned by the pinned goinfer API. Verify with `just test-ai` and `just install-ai`.

## Showcase alias synchronization

The Just alias `verify := test` inherits the `suite` parameter of `test`. The unified showcase now explicitly declares `verify.suite` with the same choices and default. If a new recipe or alias parameter is missing, `command-studio check --root examples` reports it; use `command-studio sync --root examples --no-ai --dry-run` to inspect proposed changes. Verify with `go test ./src/cmd/command-studio -run '^TestIntegrationExamples$' -count=1 -v` and `just test`.

## Admin workflow without parameters

Version 0.7.28 fixes `TypeError: i.value is not iterable` when opening a workflow without parameters. The admin execution parameter API returns an empty JSON array instead of null, and the frontend also normalizes missing or null parameter collections. No placeholder parameters are needed. Verify using `go test ./src/webui -run TestAdminWorkflowParametersEmpty -count=1` and open Parallel rendering and join in `cs admin --root examples`.
