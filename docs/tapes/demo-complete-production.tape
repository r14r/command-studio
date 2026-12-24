Output docs/assets/terminal/demo-complete-production.gif
Source docs/tapes/include/settings.tape
Set Height 900
Hide
Type "source docs/scripts/demo-env.sh examples && echo Chapter 1: The first snow > notes.txt && clear"
Enter
Sleep 2s
Show
Type `command-studio --run workflow:complete-production -P book=26 -P publish=false`
Enter
Wait+Screen@40s /\[OK\] complete-production/
Sleep 2s
Sleep 2s
Hide
Type "exit"
Enter
Sleep 1s
