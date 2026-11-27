package application
import("context";"fmt";"os/exec";"regexp";"strings";"time")
var helpCommand=regexp.MustCompile(`^\s{2,}([a-zA-Z0-9][a-zA-Z0-9_-]*)\s{2,}(.+)$`)
// Generic discovery is intentionally conservative: only commands in a Commands
// section are discovered. Parameter signatures require explicit configuration.
func(c *Catalog)discoverHelp(root,id string,a Application)error{
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel();args:=a.DiscoveryArgs;if len(args)==0{args=[]string{"--help"}};argv:=append(append([]string(nil),a.Executable...),args...);cmd:=exec.CommandContext(ctx,argv[0],argv[1:]...);cmd.Dir=root;b,e:=cmd.Output();if e!=nil{return e};if len(b)>1024*1024{return fmt.Errorf("help output too large")};inCommands:=false;for _,line:=range strings.Split(string(b),"\n"){trim:=strings.TrimSpace(line);if strings.EqualFold(trim,"commands:")||strings.EqualFold(trim,"available commands:"){inCommands=true;continue};if !inCommands{continue};if trim==""{continue};if !strings.HasPrefix(line," ")&&!strings.HasPrefix(line,"\t"){inCommands=false;continue};m:=helpCommand.FindStringSubmatch(line);if m==nil{continue};key:=id+":"+m[1];if _,ok:=c.Commands[key];ok{continue};c.Commands[key]=Command{ID:key,Application:id,Label:m[1],Description:m[2]+" (help-only discovery; configure arguments explicitly)",Group:a.Name,Args:[]string{m[1],"--help"}}};return nil
}
