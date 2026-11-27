package main
import("fmt";"os";"github.com/r14r/command-studio/internal/model";"github.com/r14r/command-studio/internal/migration";"github.com/r14r/command-studio/internal/resolver")
type uiParam = model.UIParam
var validUIFlag=model.ValidUIFlag
func applyMetadata(rs []recipe,data []byte)[]recipe{return migration.ApplyMetadata(rs,data)}
func inferredGroup(n string)string{return resolver.Group(n)}
func inferredType(p parameter)string{return resolver.Type(p)}
func migrateSource(data []byte,rs []recipe)([]byte,int){return migration.LegacyAnnotate(data,rs)}
// Both desktop and terminal binaries dispatch migrate before launching their UI.
func dispatchMigration()bool{
 if len(os.Args)<2{return false}
 if os.Args[1]=="version"||os.Args[1]=="--version"{if len(os.Args)!=2{fmt.Fprintln(os.Stderr,"version: unexpected arguments");os.Exit(2)};fmt.Println(versionString());return true}
 if os.Args[1]=="admin"||os.Args[1]=="ai"{var err error;if os.Args[1]=="admin"{err=runAdmin(os.Args[2:])}else{err=runAI(os.Args[2:])};if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)};return true}
 if os.Args[1]=="serve"{if err:=runWeb(os.Args[2:]);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)};return true}
 if os.Args[1]=="options"{if err:=runOptions(os.Args[2:]);err!=nil{fmt.Fprintln(os.Stderr,"options:",err);os.Exit(1)};return true}
 if os.Args[1]!="migrate"&&os.Args[1]!="sync"&&os.Args[1]!="check"{return false}
 if err:=runStudioConfig(os.Args[1],os.Args[2:]);err!=nil{fmt.Fprintln(os.Stderr,os.Args[1]+":",err);os.Exit(1)}
 return true
}

func safePreview(r recipe,args []string)string{
 for _,p:=range r.Params{if p.UI.Type=="password"{return "$ just "+r.Name+" [arguments hidden: password parameter]"}}
 return commandPreview(args)
}

