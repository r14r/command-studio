# Runnable examples

The example Justfile contains native recipes only. All presentation metadata is in [justfile.wizard](justfile.wizard).

```sh
just-wizard -f examples/justfile
just-wizard check -f examples/justfile
just-wizard sync -f examples/justfile --dry-run
just -f examples/justfile options-books-by-nr
```

- build-book: dynamic book and layout selection.
- regenerate-images-book: dynamic engine selection forwarded as --engine=value.
- test and deploy: static dropdowns.

Provider recipes are hidden in the UI but executable by Just. Legacy annotations remain supported for projects that have not migrated.
