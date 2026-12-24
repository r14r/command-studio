---
title: "Terminal and VHS"
permalink: /terminal/
---

## Terminal interface
```bash
command-studio terminal --root examples/basic
command-studio options --icons
command-studio options --example
just -f examples/justfile options-books-by-nr
```
{% include capture.html file="/assets/terminal/version.gif" alt="CLI version and supported icons" %}
{% include capture.html file="/assets/terminal/options.gif" alt="Dynamic recipe output" %}
{% include capture.html file="/assets/terminal/migration.gif" alt="Migration and validation" %}
Each [command page]({{ '/cli/' | relative_url }}) contains its own recording. VHS source tapes are under docs/tapes/. They run real commands. See [Documentation development]({{ '/documentation/' | relative_url }}) to reproduce recordings.
