Output docs/assets/terminal/cli-serve.gif
Source docs/tapes/include/settings.tape
Set Height 300
Hide
Type "source docs/scripts/demo-env.sh examples/basic && clear"
Enter
Sleep 2s
Show
Type `command-studio serve --no-browser --port 18080 & sleep 3`
Enter
Sleep 5s
Type `curl -s http://127.0.0.1:18080/api/project | python3 -m json.tool`
Enter
Sleep 3s
Type `kill %1`
Enter
Sleep 1s
Sleep 3s
Hide
Type "exit"
Enter
Sleep 1s
