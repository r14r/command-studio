Output docs/assets/terminal/demo-sequential-book.gif
Source docs/tapes/include/settings.tape
Set Height 740
Hide
Type "source docs/scripts/demo-env.sh examples && echo Chapter 1: The first snow > notes.txt && clear"
Enter
Sleep 2s
Show
Type `command-studio --run workflow:sequential-book -P book=26`
Enter
Wait+Screen@40s /\[OK\] sequential-book/
Sleep 2s
Sleep 2s
Hide
Type "exit"
Enter
Sleep 1s
