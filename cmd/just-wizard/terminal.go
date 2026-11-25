package main
import("fmt";"os")
func main(){
 if len(os.Args)>1&&os.Args[1]=="terminal"{os.Args=append(os.Args[:1],os.Args[2:]...);terminalMain();return}
 if dispatchMigration(){return}
 if err:=runWeb(os.Args[1:]);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
