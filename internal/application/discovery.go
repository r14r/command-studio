package application
import("context";"encoding/json";"fmt";"io";"net/url";"os";"os/exec";"strings";"time";"gopkg.in/yaml.v3")
type HTTPCommand struct{Method,URL string;Fields []HTTPField;Body bool}
type HTTPField struct{Name,In string}
type discoveredCommand struct{Name string `json:"name"`;Description string `json:"description"`;Args []string `json:"args"`;Parameters []Parameter `json:"parameters"`}
func(c *Catalog)Discover(root string)error{
 for id,a:=range c.Applications{switch a.Discovery{case "","manual":continue;case "json","typer","click","argparse","cobra":
  args:=a.DiscoveryArgs;if len(args)==0{args=[]string{"--help-json"}};ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);argv:=append(append([]string(nil),a.Executable...),args...);cmd:=exec.CommandContext(ctx,argv[0],argv[1:]...);cmd.Dir=root;data,e:=cmd.Output();cancel();if e!=nil{return fmt.Errorf("discover %s: %w",id,e)};if len(data)>1024*1024{return fmt.Errorf("discovery output too large")};var doc struct{Commands []discoveredCommand `json:"commands"`};if e=json.Unmarshal(data,&doc);e!=nil{return e};for _,x:=range doc.Commands{if x.Name==""{return fmt.Errorf("empty discovered command")};key:=id+":"+x.Name;if _,ok:=c.Commands[key];ok{continue};args:=x.Args;if len(args)==0{args=[]string{x.Name};for _,p:=range x.Parameters{args=append(args,"${params."+p.Name+"}")}};c.Commands[key]=Command{ID:key,Application:id,Label:x.Name,Description:x.Description,Group:a.Name,Args:args,Parameters:x.Parameters}}
 case "generic":if e:=c.discoverHelp(root,id,a);e!=nil{return e}
 case "openapi":if e:=c.discoverAPI(root,id,a);e!=nil{return e}
 default:return fmt.Errorf("unsupported discovery adapter %s",a.Discovery)}
 };return nil
}
type apiSchema struct{Type string `json:"type" yaml:"type"`;Enum []any `json:"enum" yaml:"enum"`;Default any `json:"default" yaml:"default"`}
type apiParam struct{Name string `json:"name" yaml:"name"`;In string `json:"in" yaml:"in"`;Required bool `json:"required" yaml:"required"`;Description string `json:"description" yaml:"description"`;Ref string `json:"$ref" yaml:"$ref"`;Schema apiSchema `json:"schema" yaml:"schema"`}
type apiOperation struct{ID string `yaml:"operationId"`;Summary string `yaml:"summary"`;Description string `yaml:"description"`;Parameters []apiParam `yaml:"parameters"`;RequestBody struct{Required bool `yaml:"required"`;Content map[string]any `yaml:"content"`;Ref string `yaml:"$ref"`} `yaml:"requestBody"`;Security []map[string][]string `yaml:"security"`}
func(c *Catalog)discoverAPI(root,id string,a Application)error{
 path,e:=localPath(root,a.OpenAPI);if e!=nil{return e};f,e:=os.Open(path);if e!=nil{return e};defer f.Close();data,e:=io.ReadAll(io.LimitReader(f,2*1024*1024+1));if e!=nil{return e};if len(data)>2*1024*1024{return fmt.Errorf("OpenAPI document too large")}
 var doc struct{Paths map[string]map[string]yaml.Node `yaml:"paths"`;Components struct{Parameters map[string]apiParam `yaml:"parameters"`} `yaml:"components"`;Security []map[string][]string `yaml:"security"`};if e=yaml.Unmarshal(data,&doc);e!=nil{return e}
 base,e:=url.Parse(a.BaseURL);if e!=nil||base.Host==""||(base.Scheme!="http"&&base.Scheme!="https")||base.User!=nil||base.RawQuery!=""||base.Fragment!=""{return fmt.Errorf("invalid OpenAPI base URL")}
 for path,methods:=range doc.Paths{if !strings.HasPrefix(path,"/")||strings.ContainsAny(path,"?#"){continue};var common []apiParam;if node,ok:=methods["parameters"];ok{if e=node.Decode(&common);e!=nil{return e}}
 for method,node:=range methods{switch method{case "get","post","put","patch","delete","head","options":default:continue}
 var op apiOperation;if e=node.Decode(&op);e!=nil{return e};if op.ID==""{continue};security:=op.Security;if security==nil{security=doc.Security};if len(security)>0{continue}
 key:=id+":"+op.ID;if _,ok:=c.Commands[key];ok{continue};cmd:=Command{ID:key,Application:id,Label:op.Summary,Description:op.Description,Group:a.Name,Confirm:method!="get"&&method!="head",HTTP:&HTTPCommand{Method:strings.ToUpper(method),URL:strings.TrimRight(a.BaseURL,"/")+path}};if cmd.Label==""{cmd.Label=op.ID}
 supported:=true;params:=map[string]apiParam{};var order []string
 for _,p:=range append(append([]apiParam(nil),common...),op.Parameters...){if p.Ref!=""{n:=strings.TrimPrefix(p.Ref,"#/components/parameters/");var ok bool;p,ok=doc.Components.Parameters[n];if !ok||p.Ref!=""{supported=false;break}};k:=p.In+":"+p.Name;if _,ok:=params[k];!ok{order=append(order,k)};params[k]=p}
 seen:=map[string]bool{};for _,k:=range order{p:=params[k];if p.In!="query"&&p.In!="path"&&p.In!="header"{if p.Required{supported=false};continue};if seen[p.Name]||p.Name==""{supported=false;break};seen[p.Name]=true
 if p.Schema.Type=="object"||p.Schema.Type=="array"{if p.Required{supported=false};continue}
 typ:="text";switch p.Schema.Type{case "integer","number":typ="number";case "boolean":typ="checkbox"};var options []string;for _,v:=range p.Schema.Enum{options=append(options,fmt.Sprint(v))};if len(options)>0{typ="select"};def:="";if p.Schema.Default!=nil{def=fmt.Sprint(p.Schema.Default)};cmd.Parameters=append(cmd.Parameters,Parameter{Name:p.Name,Type:typ,Required:p.Required||p.In=="path",Description:p.Description,Default:def,Options:options});cmd.HTTP.Fields=append(cmd.HTTP.Fields,HTTPField{p.Name,p.In})}
 if op.RequestBody.Ref!=""{supported=false};if _,ok:=op.RequestBody.Content["application/json"];ok&&!seen["body"]{cmd.HTTP.Body=true;cmd.Parameters=append(cmd.Parameters,Parameter{Name:"body",Type:"text",Label:"JSON request body",Required:op.RequestBody.Required})}else if op.RequestBody.Required{supported=false}
 if supported{c.Commands[key]=cmd}
 }};return nil
}
