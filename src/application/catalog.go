package application
import("bytes";"fmt";"io";"os";"sort";"strings";"gopkg.in/yaml.v3";"github.com/r14r/command-studio/src/model";"github.com/r14r/command-studio/src/config")
type Application struct{ Name string `yaml:"name" json:"name"`; Executable []string `yaml:"executable" json:"-"`; Discovery string `yaml:"discovery" json:"-"`; DiscoveryArgs []string `yaml:"discovery_args" json:"-"`; OpenAPI string `yaml:"openapi" json:"-"`; BaseURL string `yaml:"base_url" json:"-"` }
type Parameter struct{
 Name string `yaml:"name" json:"name"`
 Label string `yaml:"label" json:"label"`
 Description string `yaml:"description" json:"description"`
 Type string `yaml:"type" json:"type"`
 Default string `yaml:"default" json:"default"`
 Required bool `yaml:"required" json:"required"`
 Options []string `yaml:"options" json:"options"`
 Ref string `yaml:"ref" json:"ref,omitempty"`
 Provider string `yaml:"provider" json:"provider"`
 DependsOn []string `yaml:"depends_on" json:"depends_on"`
 Choices []Choice `yaml:"-" json:"choices,omitempty"`
}
type Command struct{
 ID string `yaml:"-" json:"id"`
 Application string `yaml:"application" json:"application"`
 Label string `yaml:"label" json:"label"`
 Description string `yaml:"description" json:"description"`
 Group string `yaml:"group" json:"group"`
 Confirm bool `yaml:"confirm" json:"confirm"`
 Args []string `yaml:"args" json:"-"`
 Parameters []Parameter `yaml:"parameters" json:"parameters"`
 HTTP *HTTPCommand `yaml:"-" json:"-"`
 Recipe *model.Recipe `yaml:"-" json:"-"`
}
type Catalog struct{
 Version int `yaml:"version"`
 Studio config.Settings `yaml:"studio,omitempty"`
 Groups map[string]config.Group `yaml:"groups,omitempty"`
 Defaults config.Recipe `yaml:"defaults,omitempty"`
 Patterns map[string]config.Recipe `yaml:"patterns,omitempty"`
 Recipes map[string]config.Recipe `yaml:"recipes,omitempty"`
 Applications map[string]Application `yaml:"applications"`
 Commands map[string]Command `yaml:"commands"`
 Parameters map[string]Parameter `yaml:"parameters"`
 Providers map[string]Provider `yaml:"providers"`
 Workflows map[string]Workflow `yaml:"workflows"`
 Imports []string `yaml:"imports"`
}
func Load(root string)(*Catalog,error){return LoadFile(root,config.CatalogPath(root))}
func Decode(b []byte)(*Catalog,error){
 c:=&Catalog{}
 d:=yaml.NewDecoder(bytes.NewReader(b));d.KnownFields(true);if e:=d.Decode(c);e!=nil{return nil,e};var extra any;if e:=d.Decode(&extra);e!=io.EOF{return nil,fmt.Errorf("expected one studio.yaml document")}
 if c.Version!=2&&c.Version!=3{return nil,fmt.Errorf("studio.yaml requires version 3 (or existing version 2)")}
 return c,nil
}
func LoadFile(root,path string)(*Catalog,error){
 b,e:=os.ReadFile(path);if os.IsNotExist(e){return &Catalog{Version:3,Applications:map[string]Application{},Commands:map[string]Command{}},nil};if e!=nil{return nil,e}
 c,e:=Decode(b);if e!=nil{return nil,e}
 if e=loadImports(root,c);e!=nil{return nil,e}
 if c.Applications==nil{c.Applications=map[string]Application{}};if c.Commands==nil{c.Commands=map[string]Command{}}
 for id,a:=range c.Applications{if id=="just"||(a.Discovery!="openapi"&&(len(a.Executable)==0||a.Executable[0]=="")){return nil,fmt.Errorf("invalid application: %s",id)}}
 for id,cmd:=range c.Commands{
  if strings.HasPrefix(id,"just:"){return nil,fmt.Errorf("reserved command ID: %s",id)}
  if _,ok:=c.Applications[cmd.Application];!ok{return nil,fmt.Errorf("unknown application for %s",id)}
  cmd.ID=id;if cmd.Label==""{cmd.Label=id};if cmd.Group==""{cmd.Group="Commands"}
  cmd.Parameters,e=c.Expand(cmd.Parameters);if e!=nil{return nil,fmt.Errorf("%s: %w",id,e)}
  seen:=map[string]bool{};for _,p:=range cmd.Parameters{if p.Name==""||seen[p.Name]{return nil,fmt.Errorf("invalid parameter in %s",id)};seen[p.Name]=true;switch p.Type{case "","text","password","number","path","file","select","checkbox":default:return nil,fmt.Errorf("invalid type in %s",id)}}
  c.Commands[id]=cmd
 }
 if e=c.Discover(root);e!=nil{return nil,e}
 if e=c.ValidateProviders();e!=nil{return nil,e}
 return c,nil
}
func(c *Catalog)AddRecipes(rs []model.Recipe){
 for _,r:=range rs{if r.Hidden{continue};id:="just:"+r.Name;if _,ok:=c.Commands[id];ok{continue};rr:=r
 cmd:=Command{ID:id,Application:"just",Label:r.Title(),Description:r.Description,Group:r.Group,Confirm:r.Confirm,Recipe:&rr}
 for _,p:=range r.Params{typ:=p.UI.Type;if typ==""{typ="text"};if p.Flag{typ="checkbox"};cmd.Parameters=append(cmd.Parameters,Parameter{Name:p.Name,Label:p.LabelText(),Description:p.Hint(),Type:typ,Default:p.Initial(),Required:!p.Optional()||p.UI.Required,Options:p.UI.Options})};c.Commands[id]=cmd
 }
}
func(c *Catalog)List()[]Command{out:=make([]Command,0,len(c.Commands));for _,v:=range c.Commands{out=append(out,v)};sort.Slice(out,func(i,j int)bool{if out[i].Group==out[j].Group{return out[i].ID<out[j].ID};return out[i].Group<out[j].Group});return out}
func(c *Catalog)Arguments(cmd Command,values map[string]string)([]string,error){
 a,ok:=c.Applications[cmd.Application];if !ok{return nil,fmt.Errorf("unknown application")}
 args:=append([]string(nil),a.Executable...);allowed:=map[string]string{}
 for _,p:=range cmd.Parameters{v,ok:=values[p.Name];if !ok{v=p.Default};if p.Required&&v==""{return nil,fmt.Errorf("%s is required",p.Name)};mp:=model.Parameter{Name:p.Name,UI:model.UIParam{Type:p.Type,Options:p.Options,Required:p.Required}};if e:=mp.Validate(v);e!=nil{return nil,e};allowed[p.Name]=v}
 for _,arg:=range cmd.Args{if strings.HasPrefix(arg,"${params.")&&strings.HasSuffix(arg,"}"){n:=strings.TrimSuffix(strings.TrimPrefix(arg,"${params."),"}");v,ok:=allowed[n];if !ok{return nil,fmt.Errorf("unknown parameter %s",n)};arg=v}else if strings.Contains(arg,"${"){return nil,fmt.Errorf("parameter must occupy one argument")};args=append(args,arg)}
 return args,nil
}
