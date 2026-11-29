# Command Studio showcase

All demos are available in one project: examples/justfile and examples/studio.yaml.

```bash
just demo
command-studio --root examples
command-studio --root examples --list --filter workflow
command-studio --root examples --run workflow:complete-production -P book=26
```

| Workflow | Pipeline |
|---|---|
| complete-book | Universal Python commands, dependent engine/model choices |
| sequential-book | Prompts, images, PDF, conditional validation |
| parallel-book | Prompts, images, parallel PDF/EPUB, join |
| sequential | Mixed Just and Python report |
| parallel | Mixed parallel rendering and report |
| source-pipeline | Local file input and report |
| complete-production | Twelve tasks, multiple branches, three-way rendering, optional publishing |

Individual commands demonstrate text, numeric, path, checkbox, static, dynamic and dependent selectors, ANSI colors, failures, aliases and modules. Python 3 and Just are needed. All operations are local simulations.

Older isolated examples remain as regression fixtures for migration and compatibility. The demo-* Just recipes now all open the unified showcase.
