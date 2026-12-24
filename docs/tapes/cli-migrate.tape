Output docs/assets/terminal/cli-migrate.gif
Source docs/tapes/include/settings.tape
Set Height 740
Hide
Type "source docs/scripts/demo-env.sh examples/legacy-inline && clear"
Enter
Sleep 2s
Show
Type `cat justfile`
Enter
Sleep 2s
Type `command-studio migrate --dry-run`
Enter
Sleep 3s
Type `command-studio migrate --remove-inline`
Enter
Sleep 2s
Type `cat justfile`
Enter
Sleep 2s
Sleep 3s
Hide
Type "exit"
Enter
Sleep 1s
