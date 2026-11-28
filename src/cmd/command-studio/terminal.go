package main
import("fmt";"os")
func main(){
 if len(os.Args)>1&&(os.Args[1]=="help"||os.Args[1]=="--help"||os.Args[1]=="-h"){if len(os.Args)>2{os.Args=append([]string{os.Args[0],os.Args[2],"--help"},os.Args[3:]...)}else{fmt.Print("Command Studio\nUsage: command-studio [command] [options]\nUse -l/--list to list targets or -r/--run TARGET to execute without a browser.\nCommands: serve (default), admin, ai, terminal, migrate, sync, check, options, version, help\nUse command-studio COMMAND --help for command-specific options.\n");_ = runWeb([]string{"--help"});return}}
 if len(os.Args)>1&&os.Args[1]=="terminal"{os.Args=append(os.Args[:1],os.Args[2:]...);terminalMain();return}
 if dispatchMigration(){return}
 if err:=runWeb(os.Args[1:]);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
