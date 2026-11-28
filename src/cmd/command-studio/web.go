package main
import("flag";"fmt";"os";"path/filepath";"context";"os/signal";"github.com/r14r/command-studio/src/application";"github.com/r14r/command-studio/src/webui")
func runWeb(args []string)error{
 fs:=newCLIFlags("serve");root:=fs.String("root",".","project root");file:=fs.String("justfile","","justfile");fs.alias("f","justfile");fs.alias("file","justfile");fs.alias("r","run");fs.alias("c","config");fs.alias("p","port");fs.alias("s","static");fs.StringVar(&studioConfigOverride,"config","","configuration file (default studio.yaml)");list:=fs.Bool("list",false,"list commands and workflows");fs.alias("l","list");filter:=fs.String("filter","","filter list by type: command or workflow");run:=fs.String("run","","execute a command or workflow by number or slug");var values cliValues;fs.Var(&values,"param","parameter name=value (repeatable)");fs.alias("P","param");port:=fs.Int("port",8080,"local web port");static:=fs.String("static","","optional external frontend directory (development override)");noBrowser:=fs.Bool("no-browser",false,"do not open a browser window");debug:=fs.Bool("debug",false,"trace project discovery");fs.alias("d","debug")
 if e:=fs.Parse(args);e!=nil{if e==flag.ErrHelp{return nil};return e};if fs.NArg()!=0{return fmt.Errorf("unexpected arguments; use --param name=value")};if *run==""{set:=false;fs.Visit(func(f *flag.Flag){if f.Name=="run"{set=true}});if set{return fmt.Errorf("--run requires a nonempty target")}};if *list&&*run!=""{return fmt.Errorf("--list and --run are mutually exclusive")};if len(values)>0&&*run==""{return fmt.Errorf("--param requires --run")}
 if e:=validateTargetFilter(*filter);e!=nil{return e};if *filter!=""&&!*list{return fmt.Errorf("--filter requires --list")}
 debugEnabled=*debug
 abs,e:=filepath.Abs(*root);if e!=nil{return e};path:=configPath(abs,"");if e=rejectLegacyCatalog(abs,path);e!=nil{return e};catalog,e:=application.LoadFile(abs,path);if e!=nil{return e}
 dir,jf,rs,e:=loadProject(abs,*file);if e!=nil{if *file!=""||len(catalog.Commands)==0{return e};if !isNoJustfile(abs){return e};dir=abs;jf=""}
 catalog.AddRecipes(rs)
 if e=catalog.PrepareWorkflows();e!=nil{return e}
 server:=&webui.Server{Root:dir,Justfile:jf,Catalog:catalog,Recipes:rs};if *list{return printTargets(os.Stdout,catalog,*filter)};if *run!=""{target,e:=resolveTarget(catalog,*run);if e!=nil{return e};ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt);defer cancel();return server.RunCLI(ctx,target.id,target.workflow,map[string]string(values),os.Stdout)};return server.Serve(*port,*static,!*noBrowser)
}
func isNoJustfile(root string)bool{entries,e:=os.ReadDir(root);if e!=nil{return false};for _,x:=range entries{switch x.Name(){case "justfile","Justfile","JUSTFILE",".justfile":return false}};return true}
