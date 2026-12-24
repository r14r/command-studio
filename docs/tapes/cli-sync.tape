Output docs/assets/terminal/cli-sync.gif
Source docs/tapes/include/settings.tape
Set Height 320
Hide
Type "source docs/scripts/demo-env.sh examples/basic && clear"
Enter
Sleep 2s
Show
Type `printf '\n# Lint sources.\nlint:\n    @echo ok\n' >> justfile`
Enter
Sleep 1s
Type `command-studio sync --interactive`
Enter
Sleep 2s
Type `y`
Enter
Sleep 2s
Type `grep -A4 'lint:' studio.yaml`
Enter
Sleep 2s
Type `command-studio sync`
Enter
Sleep 2s
Sleep 3s
Hide
Type "exit"
Enter
Sleep 1s
