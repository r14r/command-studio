package main
import("flag";"fmt";"os";"path/filepath";"github.com/r14r/just-wizard/internal/application";"github.com/r14r/just-wizard/internal/webui")
func runWeb(args []string)error{
 fs:=flag.NewFlagSet("serve",flag.ContinueOnError);root:=fs.String("root",".","project root");file:=fs.String("justfile","","justfile");fs.StringVar(file,"f","","justfile alias");fs.StringVar(&wizardConfigOverride,"config","","sidecar");port:=fs.Int("port",8080,"local web port");static:=fs.String("static","","built frontend directory")
 if e:=fs.Parse(args);e!=nil{return e};if fs.NArg()!=0{return fmt.Errorf("unexpected arguments")}
 abs,e:=filepath.Abs(*root);if e!=nil{return e};catalog,e:=application.Load(abs);if e!=nil{return e}
 dir,jf,rs,e:=loadProject(abs,*file);if e!=nil{if *file!=""||len(catalog.Commands)==0{return e};if !isNoJustfile(abs){return e};dir=abs;jf=""}
 catalog.AddRecipes(rs)
 if e=catalog.PrepareWorkflows();e!=nil{return e}
 if *static==""{exe,e:=os.Executable();if e!=nil{return e};*static=filepath.Join(filepath.Dir(exe),"web")}
 return (&webui.Server{Root:dir,Justfile:jf,Catalog:catalog,Recipes:rs}).Serve(*port,*static)
}
func isNoJustfile(root string)bool{entries,e:=os.ReadDir(root);if e!=nil{return false};for _,x:=range entries{switch x.Name(){case "justfile","Justfile","JUSTFILE",".justfile":return false}};return true}
