package main
import("flag";"fmt";"os";"path/filepath";"github.com/r14r/command-studio/internal/application";"github.com/r14r/command-studio/internal/webui")
func runWeb(args []string)error{
 fs:=newCLIFlags("serve");root:=fs.String("root",".","project root");file:=fs.String("justfile","","justfile");fs.alias("f","justfile");fs.alias("file","justfile");fs.alias("r","root");fs.alias("c","config");fs.alias("p","port");fs.alias("s","static");fs.StringVar(&studioConfigOverride,"config","","configuration file (default studio.yaml)");port:=fs.Int("port",8080,"local web port");static:=fs.String("static","","optional external frontend directory (development override)");noBrowser:=fs.Bool("no-browser",false,"do not open a browser window");debug:=fs.Bool("debug",false,"trace project discovery");fs.alias("d","debug")
 if e:=fs.Parse(args);e!=nil{if e==flag.ErrHelp{return nil};return e};if fs.NArg()!=0{return fmt.Errorf("unexpected arguments")}
 debugEnabled=*debug
 abs,e:=filepath.Abs(*root);if e!=nil{return e};path:=configPath(abs,"");if e=rejectLegacyCatalog(abs,path);e!=nil{return e};catalog,e:=application.LoadFile(abs,path);if e!=nil{return e}
 dir,jf,rs,e:=loadProject(abs,*file);if e!=nil{if *file!=""||len(catalog.Commands)==0{return e};if !isNoJustfile(abs){return e};dir=abs;jf=""}
 catalog.AddRecipes(rs)
 if e=catalog.PrepareWorkflows();e!=nil{return e}
 return (&webui.Server{Root:dir,Justfile:jf,Catalog:catalog,Recipes:rs}).Serve(*port,*static,!*noBrowser)
}
func isNoJustfile(root string)bool{entries,e:=os.ReadDir(root);if e!=nil{return false};for _,x:=range entries{switch x.Name(){case "justfile","Justfile","JUSTFILE",".justfile":return false}};return true}
