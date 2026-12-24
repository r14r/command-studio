Output docs/assets/terminal/demo-parallel-book.gif
Source docs/tapes/include/settings.tape
Set Height 860
Hide
Type "source docs/scripts/demo-env.sh examples && echo Chapter 1: The first snow > notes.txt && clear"
Enter
Sleep 2s
Show
Type `command-studio --run workflow:parallel-book -P book=26`
Enter
Wait+Screen@40s /\[OK\] parallel-book/
Sleep 2s
Sleep 2s
Hide
Type "exit"
Enter
Sleep 1s
