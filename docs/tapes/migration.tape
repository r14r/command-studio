Output docs/assets/terminal/migration.gif
Set Shell "bash"
Set FontSize 18
Set Width 1240
Set Height 740
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Type "demo=$(mktemp -d)"
Enter
Sleep 2s
Type "cp examples/legacy-inline/justfile \"$demo/justfile\""
Enter
Sleep 2s
Type "./dist/just-wizard-terminal migrate --root \"$demo\" --remove-inline"
Enter
Sleep 2s
Type "cat \"$demo/wizard.justfile.yaml\""
Enter
Sleep 2s
Type "./dist/just-wizard-terminal check --root \"$demo\""
Enter
Sleep 2s
Sleep 3s
