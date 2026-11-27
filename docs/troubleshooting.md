---
title: "Troubleshooting and security"
permalink: /troubleshooting/
---

## Build failures
Run just doctor, go mod tidy, just ci and just test-integration. Node and Go releases must support the host OS. A missing web index means just build-web has not completed.

## Missing dropdown options
Run the options-* recipe directly. Check stdout, provider format, dependencies and configured IDs. Avoid extraneous logging on provider stdout.

## Invalid configuration
Use command-studio check for the Just sidecar and inspect server startup errors for studio.yaml. Restart after edits.

## Resume rejected
Re-enter identical parameter values. Older imported JSON history cannot reliably resume. External program or file changes are not fully fingerprinted.

## Security
Bind only to loopback; never expose this backend publicly. Run only trusted project configurations, because commands and providers execute as the host user. Run starts without a confirmation popup, so inspect destructive commands before clicking. Logs may contain sensitive output; do not publish actual project history. Explorer revision checking is not a transactional filesystem lock.

## llama-server aborts before loading a model

If dyld reports a missing libggml.0.dylib, repair Homebrew linkage or build an independent CPU runtime. See [AI administration]({{ '/ai/' | relative_url }}) for diagnostics and recovery commands.
