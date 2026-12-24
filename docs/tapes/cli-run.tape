Output docs/assets/terminal/cli-run.gif
Source docs/tapes/include/settings.tape
Set Height 900
Hide
Type "source docs/scripts/demo-env.sh examples && clear"
Enter
Sleep 2s
Show
Type `command-studio --run hello`
Enter
Sleep 2s
Type `command-studio --run workflow:parallel-book -P book=26`
Enter
Wait+Screen@40s /OK\] parallel-book/
Sleep 3s
Type `command-studio --run fail; echo "exit code: $?"`
Enter
Sleep 2s
Sleep 3s
Hide
Type "exit"
Enter
Sleep 1s
