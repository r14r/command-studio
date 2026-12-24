Output docs/assets/terminal/demo-source-pipeline.gif
Source docs/tapes/include/settings.tape
Set Height 320
Hide
Type "source docs/scripts/demo-env.sh examples && echo Chapter 1: The first snow > notes.txt && clear"
Enter
Sleep 2s
Show
Type `command-studio --run workflow:source-pipeline -P source=notes.txt`
Enter
Wait+Screen@40s /\[OK\] source-pipeline/
Sleep 2s
Sleep 2s
Hide
Type "exit"
Enter
Sleep 1s
