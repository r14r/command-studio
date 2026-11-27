package registry
import("path/filepath";"sort";"github.com/r14r/command-studio/internal/model";"github.com/r14r/command-studio/internal/config")
func OverlayParam(u model.UIParam,p config.Parameter)model.UIParam{
 for _,v:=range []struct{dst *string;src *string}{{&u.Type,p.Type},{&u.Label,p.Label},{&u.Description,p.Description},{&u.Min,p.Min},{&u.Max,p.Max},{&u.Source,p.Source},{&u.FlagName,p.Flag}}{if v.src!=nil{*v.dst=*v.src}}
 if p.Default!=nil{u.Default=*p.Default;u.HasDefault=true}
 if p.Required!=nil{u.Required=*p.Required}
 if p.Options!=nil{u.Options=append([]string(nil),(*p.Options)...)}
 // An explicitly selected source or static list replaces its inherited counterpart.
 if p.Source!=nil&&*p.Source!=""&&p.Options==nil{u.Options=nil}
 if p.Options!=nil&&p.Source==nil{u.Source=""}
 return u
}
func OverlayRecipe(r model.Recipe,m config.Recipe)model.Recipe{
 for _,v:=range []struct{dst *string;src *string}{{&r.Group,m.Group},{&r.Label,m.Label},{&r.Description,m.Description},{&r.Icon,m.Icon}}{if v.src!=nil{*v.dst=*v.src}}
 if m.Confirm!=nil{r.Confirm=*m.Confirm};if m.Hidden!=nil{r.Hidden=*m.Hidden}
 r.Params=append([]model.Parameter(nil),r.Params...)
 existing:=map[string]bool{};star:=false
 for i:=range r.Params{p:=&r.Params[i];existing[p.Name]=true;star=star||p.Kind=="star";p.UI=OverlayParam(p.UI,m.Parameters[p.Name])}
 if star{names:=[]string{};for n:=range m.Parameters{if !existing[n]{names=append(names,n)}};sort.Strings(names)
 for _,n:=range names{u:=OverlayParam(model.UIParam{},m.Parameters[n]);if model.ValidUIFlag.MatchString(u.FlagName){r.Params=append(r.Params,model.Parameter{Name:n,UI:u,UIOnly:true})}}}
 return r
}
func Apply(rs []model.Recipe,c *config.Config)[]model.Recipe{
 out:=make([]model.Recipe,0,len(rs));seen:=map[string]bool{};patterns:=[]string{}
 for pattern:=range c.Patterns{patterns=append(patterns,pattern)};sort.Strings(patterns)
 for _,r:=range rs{
  r=OverlayRecipe(r,c.Defaults)
  for _,pattern:=range patterns{if ok,_:=filepath.Match(pattern,r.Name);ok{r=OverlayRecipe(r,c.Patterns[pattern])}}
  r=OverlayRecipe(r,c.Recipes[r.Name])
  key:=r.Name+"\x00"+r.Group;if !seen[key]{seen[key]=true;out=append(out,r)}
 }
 return out
}
