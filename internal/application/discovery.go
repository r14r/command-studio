package application
import("context";"encoding/json";"fmt";"io";"net/url";"os";"os/exec";"sort";"strings";"time")
type HTTPCommand struct{Method,URL string;Query []string}
type discoveredCommand struct{Name string `json:"name"`;Description string `json:"description"`;Args []string `json:"args"`;Parameters []Parameter `json:"parameters"`}
func(c *Catalog)Discover(root string)error{
 for id,a:=range c.Applications{switch a.Discovery{case "","manual":continue;case "json","typer","click","argparse","cobra":
  args:=a.DiscoveryArgs;if len(args)==0{args=[]string{"--help-json"}};ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);argv:=append(append([]string(nil),a.Executable...),args...);cmd:=exec.CommandContext(ctx,argv[0],argv[1:]...);cmd.Dir=root;data,e:=cmd.Output();cancel();if e!=nil{return fmt.Errorf("discover %s: %w",id,e)};if len(data)>1024*1024{return fmt.Errorf("discovery output too large")};var doc struct{Commands []discoveredCommand `json:"commands"`};if e=json.Unmarshal(data,&doc);e!=nil{return e};for _,x:=range doc.Commands{if x.Name==""{return fmt.Errorf("empty discovered command")};key:=id+":"+x.Name;if _,ok:=c.Commands[key];ok{continue};args:=x.Args;if len(args)==0{args=[]string{x.Name};for _,p:=range x.Parameters{args=append(args,"${params."+p.Name+"}")}};c.Commands[key]=Command{ID:key,Application:id,Label:x.Name,Description:x.Description,Group:a.Name,Args:args,Parameters:x.Parameters}}
 case "generic":if e:=c.discoverHelp(root,id,a);e!=nil{return e}
 case "openapi":if e:=c.discoverAPI(root,id,a);e!=nil{return e}
 default:return fmt.Errorf("unsupported discovery adapter %s",a.Discovery)}
 };return nil
}
func(c *Catalog)discoverAPI(root,id string,a Application)error{
 path,e:=localPath(root,a.OpenAPI);if e!=nil{return e};f,e:=os.Open(path);if e!=nil{return e};defer f.Close();data,e:=io.ReadAll(io.LimitReader(f,2*1024*1024+1));if e!=nil{return e};if len(data)>2*1024*1024{return fmt.Errorf("OpenAPI document too large")}
 var doc struct{Paths map[string]map[string]json.RawMessage `json:"paths"`};if e=json.Unmarshal(data,&doc);e!=nil{return e};base,e:=url.Parse(a.BaseURL);if e!=nil||base.Host==""||(base.Scheme!="http"&&base.Scheme!="https")||base.User!=nil||base.RawQuery!=""||base.Fragment!=""{return fmt.Errorf("invalid OpenAPI base URL")}
 for path,methods:=range doc.Paths{if !strings.HasPrefix(path,"/")||strings.Contains(path,"{"){continue};for method,raw:=range methods{if method!="get"{continue};var op struct{ID string `json:"operationId"`;Summary string `json:"summary"`;Description string `json:"description"`;Parameters []struct{Name string `json:"name"`;In string `json:"in"`;Required bool `json:"required"`;Schema struct{Type string `json:"type"`;Enum []string `json:"enum"`} `json:"schema"`} `json:"parameters"`};if e=json.Unmarshal(raw,&op);e!=nil{return e};if op.ID==""{continue};key:=id+":"+op.ID;if _,ok:=c.Commands[key];ok{continue};target:=strings.TrimRight(a.BaseURL,"/")+path;cmd:=Command{ID:key,Application:id,Label:op.Summary,Description:op.Description,Group:a.Name,HTTP:&HTTPCommand{Method:"GET",URL:target}};if cmd.Label==""{cmd.Label=op.ID};supported:=true;for _,p:=range op.Parameters{if p.In!="query"{if p.Required{supported=false};continue};typ:="text";if len(p.Schema.Enum)>0{typ="select"};cmd.Parameters=append(cmd.Parameters,Parameter{Name:p.Name,Type:typ,Required:p.Required,Options:p.Schema.Enum});cmd.HTTP.Query=append(cmd.HTTP.Query,p.Name)};if supported{sort.Strings(cmd.HTTP.Query);c.Commands[key]=cmd}}}
 return nil
}
