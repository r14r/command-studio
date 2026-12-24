Output docs/assets/terminal/cli-prompt.gif
Source docs/tapes/include/settings.tape
Set Height 380
Hide
Type "source docs/scripts/demo-env.sh examples/basic && clear"
Enter
Sleep 2s
Show
Type `command-studio --prompt | cut -c1-120 | head -12`
Enter
Sleep 3s
Type `command-studio --prompt > studio-prompt.md`
Enter
Sleep 1s
Type `wc -l studio-prompt.md`
Enter
Sleep 1s
Sleep 3s
Hide
Type "exit"
Enter
Sleep 1s
