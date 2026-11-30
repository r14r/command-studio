# Command Studio 1.0 roadmap

Baseline reviewed: a1f2835 (0.7.28). Do not publish 1.0 until the mandatory release gates pass.

| Phase | Target | Scope |
| --- | --- | --- |
| P0 | 0.7.29 | Repository hygiene, quality baseline, initial CI |
| P1 | 0.8.0 | Execution service, normalized configuration, shared infrastructure |
| P2 | 0.8.1 | Resume integrity, confirmation, ownership, validation, filesystem and session security |
| P3 | 0.9.0 | Semantic ordering, AI catalog consistency, model integrity and admin UI |
| P4 | 0.9.1 | Regression, API, E2E, performance and history scalability |
| P5 | 1.0.0-rc.1 | Platform builds, release packages, licenses and upgrade tests |
| P6 | 1.0.0 | Acceptance, migration/rollback and publication |

## P0 quality baseline

- Remove tracked runtime history and generated metadata; prevent reintroduction.
- Use locked npm dependencies in builds.
- Run `just quality-baseline` for coverage and formatting reports.
- Run `just format-go` in a dedicated mechanical change; enforce `just format-go-check` once clean.
- Run `just typecheck-frontend`, `just format-frontend-check`, `just check-duplicates` and `just test-security` to establish initial debt.
- CI must pass core Go tests, vet, real Just integration, frontend tests and embedded frontend build.
- Race detection requires a supported CGO host.

## Release blockers

Execution confirmation must be effective, workflow resume must fingerprint actual commands, concurrent execution must have project-level ownership, AI catalog references must remain consistent, model identity must be verified, file access and local API security must be hardened. Establish measured coverage and vulnerability baselines before setting enforced thresholds.

## Status

P0 is in progress. Do not equate adding quality commands with passing them. Runtime history was removed from the current tree, not rewritten out of Git history. Review historical data for secrets before publication.
