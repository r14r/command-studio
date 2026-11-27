package main
import("flag";"bufio";"fmt";"os";"context";"github.com/r14r/command-studio/internal/executor";"strconv";"strings")
func terminalMain(){
 if dispatchMigration(){return}
 root,file,debug,err:=studioFlags(os.Args[1:]);if err!=nil{if err!=flag.ErrHelp{fmt.Fprintln(os.Stderr,err);os.Exit(1)};return}
 debugEnabled=debug
 debugStartup()
 debugLog("terminal start root=%q justfile=%q",root,file)
 dir,jf,rs,err:=loadProject(root,file);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 debugLog("terminal ready recipes=%d",len(rs))
 in:=bufio.NewReader(os.Stdin)
 ask:=func(s string)string{fmt.Print(s);v,e:=in.ReadString('\n');if e!=nil{os.Exit(0)};return strings.TrimSuffix(strings.TrimSuffix(v,"\n"),"\r")}
 choose:=func(Title string,items []string)int{fmt.Println("\n"+Title);for i,s:=range items{fmt.Printf("%d  %s\n",i+1,s)};n,_:=strconv.Atoi(ask("0 Back / Exit: "));return n-1}
 cfg,e:=readStudioConfig(configPath(dir,jf));if e!=nil{fmt.Fprintln(os.Stderr,e);return};if cfg==nil{cfg=&studioConfig{}}
 groups:=orderedRecipeGroups(rs,cfg.Groups)
 for{Title:=cfg.Studio.Title;if Title==""{Title="Command Studio"};g:=choose(Title,groups);if g<0{return};if g>=len(groups){continue};var choices []recipe;var labels []string;for _,r:=range rs{if r.Group==groups[g]&&!r.Hidden{choices=append(choices,r);labels=append(labels,r.Title()+" — "+r.Description)}};i:=choose(groups[g],labels);if i<0||i>=len(choices){continue};r:=choices[i];debugLog("selected recipe=%q",r.Name);r,e:=resolveParameterSources(r,dir,jf,rs);if e!=nil{debugLog("selector resolution failed: %v",e);fmt.Println("Could not load parameter choices:",e);continue};var vals []string;cancelled:=false;for _,p:=range r.Params{v:="";if len(p.UI.Options)>0{items:=append([]string(nil),p.UI.Options...);offset:=0;if p.Optional(){items=append([]string{"Use default / omit"},items...);offset=1};n:=choose(p.LabelText(),items);if n<0||n>=len(items){cancelled=true;break};if n>=offset{v=items[n]}}else{v=ask(p.LabelText()+" ("+p.Hint()+"): ")};if v==""{v=p.Initial()};vals=append(vals,v)};if cancelled{continue};args,e:=recipeArgs(r,vals);if e!=nil{debugLog("argument validation error: %v",e);fmt.Println(e);continue};debugLog("command preview: %s",safePreview(r,args));fmt.Println(safePreview(r,args));if ask("Run recipe? [y/N] ")!="y"{continue};cmd:=executor.Command(context.Background(),dir,jf,args...);cmd.Dir=dir;cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr;cmd.Stdin=os.Stdin;debugLog("recipe start=%q cwd=%q",r.Name,dir);e=cmd.Run();debugLog("recipe finished=%q err=%v",r.Name,e);if e!=nil{fmt.Println(e)}}
}
