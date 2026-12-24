Output docs/assets/terminal/cli-check.gif
Source docs/tapes/include/settings.tape
Set Height 240
Hide
Type "source docs/scripts/demo-env.sh examples/basic && clear"
Enter
Sleep 2s
Show
Type `command-studio check; echo "exit code: $?"`
Enter
Sleep 2s
Type `printf '\n# Lint sources.\nlint:\n    @echo ok\n' >> justfile`
Enter
Sleep 1s
Type `command-studio check; echo "exit code: $?"`
Enter
Sleep 2s
Sleep 3s
Hide
Type "exit"
Enter
Sleep 1s
