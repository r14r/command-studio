Output docs/assets/terminal/demo-commands.gif
Source docs/tapes/include/settings.tape
Set Height 700
Hide
Type "source docs/scripts/demo-env.sh examples && echo Chapter 1: The first snow > notes.txt && clear"
Enter
Sleep 2s
Show
Type `command-studio --run just:build`
Enter
Wait+Screen@40s /\[OK\] just:build/
Sleep 2s
Type `command-studio --run just:fail`
Enter
Wait+Screen@40s /run just:fail: failed/
Sleep 2s
Type `command-studio --run configure -P engine=remote -P model=remote-fast`
Enter
Wait+Screen@40s /\[OK\] configure/
Sleep 2s
Sleep 2s
Hide
Type "exit"
Enter
Sleep 1s
