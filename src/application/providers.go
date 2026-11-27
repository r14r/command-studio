package application
import("bytes";"context";"encoding/json";"fmt";"io";"os";"os/exec";"github.com/r14r/command-studio/src/executor";"github.com/r14r/command-studio/src/resolver";"path/filepath";"strings";"sync";"time";"gopkg.in/yaml.v3")
type Choice struct{Value string `json:"value" yaml:"value"`;Label string `json:"label" yaml:"label"`}
type Provider struct{
 Type string `yaml:"type"`
 Application string `yaml:"application"`
 Args []string `yaml:"args"`
 Format string `yaml:"format"`
 Path string `yaml:"path"`
 Values []string `yaml:"values"`
 DependsOn []string `yaml:"depends_on"`
 TTL int `yaml:"ttl"`
}
func mergeMap[V any](dst *map[string]V,src map[string]V)error{if *dst==nil{*dst=map[string]V{}};for k,v:=range src{if _,ok:=(*dst)[k];ok{return fmt.Errorf("duplicate imported ID %s",k)};(*dst)[k]=v};return nil}
func localPath(root,name string)(string,error){
 if filepath.IsAbs(name){return "",fmt.Errorf("absolute path not allowed: %s",name)}
 p:=filepath.Join(root,name);base,e:=filepath.EvalSymlinks(root);if e!=nil{return "",e};actual,e:=filepath.EvalSymlinks(p);if e!=nil{return "",e};rel,e:=filepath.Rel(base,actual);if e!=nil||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return "",fmt.Errorf("path outside project")};return actual,nil
}
func loadImports(root string,c *Catalog)error{
 for _,name:=range c.Imports{p,e:=localPath(root,name);if e!=nil{return e};b,e:=os.ReadFile(p);if e!=nil{return e};var x Catalog;d:=yaml.NewDecoder(bytes.NewReader(b));d.KnownFields(true);if e=d.Decode(&x);e!=nil{return e};var extra any;if e=d.Decode(&extra);e!=io.EOF{return fmt.Errorf("multiple documents in %s",name)};if len(x.Imports)>0{return fmt.Errorf("nested imports not supported")};if len(x.Recipes)>0||len(x.Groups)>0||len(x.Patterns)>0{return fmt.Errorf("Just metadata must be in studio.yaml, not imports")};if x.Version!=0&&x.Version!=2&&x.Version!=3{return fmt.Errorf("invalid imported schema version")}
 if e=mergeMap(&c.Applications,x.Applications);e!=nil{return e};if e=mergeMap(&c.Commands,x.Commands);e!=nil{return e};if e=mergeMap(&c.Parameters,x.Parameters);e!=nil{return e};if e=mergeMap(&c.Providers,x.Providers);e!=nil{return e};if e=mergeMap(&c.Workflows,x.Workflows);e!=nil{return e}}
 return nil
}
func(c *Catalog)Expand(ps []Parameter)([]Parameter,error){
 out:=append([]Parameter(nil),ps...)
 for i,p:=range out{if p.Ref!=""{base,ok:=c.Parameters[p.Ref];if !ok{return nil,fmt.Errorf("unknown parameter %s",p.Ref)};if base.Name==""{base.Name=p.Ref};if p.Name!=""{base.Name=p.Name};if p.Label!=""{base.Label=p.Label};if p.Description!=""{base.Description=p.Description};if p.Type!=""{base.Type=p.Type};if p.Default!=""{base.Default=p.Default};if p.Required{base.Required=true};if p.Options!=nil{base.Options=p.Options};if p.Provider!=""{base.Provider=p.Provider};if p.DependsOn!=nil{base.DependsOn=p.DependsOn};out[i]=base}}
 return out,nil
}
func(c *Catalog)ValidateProviders()error{
 for id,p:=range c.Providers{switch p.Type{case "static","file","directory":case "command":if _,ok:=c.Applications[p.Application];!ok&&p.Application!="just"{return fmt.Errorf("provider %s: unknown application",id)};default:return fmt.Errorf("provider %s: invalid type",id)};if p.TTL<0||p.TTL>86400{return fmt.Errorf("provider %s: invalid TTL",id)}}
 for id,cmd:=range c.Commands{if e:=c.validateParameters(cmd.Parameters);e!=nil{return fmt.Errorf("%s: %w",id,e)}};return nil
}
func(c *Catalog)validateParameters(ps []Parameter)error{
 seen:=map[string]bool{};for _,p:=range ps{if p.Name==""||seen[p.Name]{return fmt.Errorf("duplicate or empty parameter")};seen[p.Name]=true}
 done:=map[string]bool{};for _,p:=range ps{if p.Provider!=""{v,ok:=c.Providers[p.Provider];if !ok{return fmt.Errorf("unknown provider %s",p.Provider)};if len(p.Options)>0{return fmt.Errorf("%s: options and provider conflict",p.Name)};for _,d:=range append(append([]string(nil),p.DependsOn...),v.DependsOn...){if !done[d]{return fmt.Errorf("%s: dependency %s must precede parameter",p.Name,d)}}};done[p.Name]=true};return nil
}
type cacheEntry struct{until time.Time;choices []Choice}
type ProviderEngine struct{mu sync.Mutex;cache map[string]cacheEntry;Root,Justfile string;Catalog *Catalog}
func(e *ProviderEngine)Resolve(ctx context.Context,ps []Parameter,values map[string]string)([]Parameter,error){
 result:=append([]Parameter(nil),ps...);effective:=map[string]string{}
 for _,p:=range ps{v,ok:=values[p.Name];if !ok{v=p.Default};effective[p.Name]=v}
 for i,p:=range result{if p.Provider==""{continue};provider:=e.Catalog.Providers[p.Provider];ready:=true;for _,d:=range append(append([]string(nil),p.DependsOn...),provider.DependsOn...){if effective[d]==""{ready=false}};if !ready{result[i].Choices=[]Choice{};result[i].Options=[]string{};continue}
 choices,err:=e.choices(ctx,p.Provider,provider,effective);if err!=nil{return nil,fmt.Errorf("%s: %w",p.Name,err)};result[i].Choices=choices;result[i].Options=nil;for _,v:=range choices{result[i].Options=append(result[i].Options,v.Value)}}
 return result,nil
}
func interpolate(args []string,values map[string]string)([]string,error){out:=append([]string(nil),args...);for i,a:=range out{if strings.HasPrefix(a,"${params.")&&strings.HasSuffix(a,"}"){key:=strings.TrimSuffix(strings.TrimPrefix(a,"${params."),"}");v,ok:=values[key];if !ok{return nil,fmt.Errorf("unknown parameter %s",key)};out[i]=v}else if strings.Contains(a,"${"){return nil,fmt.Errorf("placeholder must occupy one argument")}};return out,nil}
func(e *ProviderEngine)choices(ctx context.Context,id string,p Provider,values map[string]string)([]Choice,error){
 args,err:=interpolate(p.Args,values);if err!=nil{return nil,err};keyBytes,_:=json.Marshal(args);key:=id+string(keyBytes)
 e.mu.Lock();cached,ok:=e.cache[key];e.mu.Unlock();if ok&&time.Now().Before(cached.until){return append([]Choice(nil),cached.choices...),nil}
 var data []byte;var choices []Choice
 switch p.Type{case "static":for _,v:=range p.Values{choices=append(choices,Choice{v,v})}
 case "directory":path,err:=localPath(e.Root,p.Path);if err!=nil{return nil,err};entries,err:=os.ReadDir(path);if err!=nil{return nil,err};for _,v:=range entries{if v.IsDir(){choices=append(choices,Choice{v.Name(),v.Name()})}}
 case "file":path,err:=localPath(e.Root,p.Path);if err!=nil{return nil,err};f,err:=os.Open(path);if err!=nil{return nil,err};defer f.Close();data,err=io.ReadAll(io.LimitReader(f,65537));if err!=nil{return nil,err}
 case "command":ctx,cancel:=context.WithTimeout(ctx,resolver.DefaultSourceTimeout);defer cancel();var cmd *exec.Cmd;if p.Application=="just"{if e.Justfile==""||len(args)!=1||!strings.HasPrefix(args[0],"options-"){return nil,fmt.Errorf("Just provider requires one options-* recipe")};cmd=executor.Command(ctx,e.Root,e.Justfile,args[0])}else{a:=e.Catalog.Applications[p.Application];argv:=append(append([]string(nil),a.Executable...),args...);if len(argv)==0{return nil,fmt.Errorf("empty provider executable")};cmd=executor.Process(ctx,e.Root,argv[0],argv[1:]...)};cmd.Dir=e.Root;pipe,err:=cmd.StdoutPipe();if err!=nil{return nil,err};if err=cmd.Start();err!=nil{return nil,err};data,err=io.ReadAll(io.LimitReader(pipe,65537));if len(data)>65536{cancel()};wait:=cmd.Wait();if len(data)>65536{return nil,fmt.Errorf("provider output exceeds 64 KiB")};if ctx.Err()!=nil{return nil,fmt.Errorf("provider %s interrupted or timed out: %w",id,ctx.Err())};if err!=nil{return nil,err};if wait!=nil{return nil,wait}
 }
 if len(data)>65536{return nil,fmt.Errorf("provider output exceeds 64 KiB")}
 if data!=nil{if p.Format=="json"{if err:=json.Unmarshal(data,&choices);err!=nil{var list []string;if e:=json.Unmarshal(data,&list);e!=nil{return nil,err};for _,v:=range list{choices=append(choices,Choice{v,v})}}}else{for _,v:=range strings.Split(string(data),"\n"){v=strings.TrimSpace(v);if v!=""{choices=append(choices,Choice{v,v})}}}}
 seen:=map[string]bool{};out:=[]Choice{};for _,v:=range choices{if v.Value==""||seen[v.Value]{continue};seen[v.Value]=true;if v.Label==""{v.Label=v.Value};out=append(out,v)};if len(out)>500{return nil,fmt.Errorf("too many provider choices")}
 if p.TTL>0{e.mu.Lock();if e.cache==nil||len(e.cache)>256{e.cache=map[string]cacheEntry{}};e.cache[key]=cacheEntry{time.Now().Add(time.Duration(p.TTL)*time.Second),out};e.mu.Unlock()};return out,nil
}
