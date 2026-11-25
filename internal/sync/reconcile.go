package sync
import("sort";"strings";"github.com/r14r/just-wizard/internal/model";"github.com/r14r/just-wizard/internal/config";"github.com/r14r/just-wizard/internal/resolver";"github.com/r14r/just-wizard/internal/executor")
func ptr[T any](v T)*T{return &v}
func ExportParam(p model.Parameter)config.Parameter{
 u:=p.UI;m:=config.Parameter{}
 for _,v:=range []struct{dst **string;src string}{{&m.Type,u.Type},{&m.Label,u.Label},{&m.Description,u.Description},{&m.Min,u.Min},{&m.Max,u.Max},{&m.Source,u.Source},{&m.Flag,u.FlagName}}{if v.src!=""{*v.dst=ptr(v.src)}}
 if m.Type==nil{m.Type=ptr(resolver.Type(p))}
 if u.HasDefault{m.Default=ptr(u.Default)};if u.Required{m.Required=ptr(true)}
 if len(u.Options)>0{m.Options=ptr(append([]string(nil),u.Options...))}
 return m
}
func ExportRecipe(r model.Recipe)config.Recipe{
 g:=r.Group;if g==""||g=="Ungrouped"{g=resolver.Group(r.Name)};r.Group=g
 m:=config.Recipe{Group:ptr(g),Icon:ptr(r.IconID()),Parameters:map[string]config.Parameter{}}
 if r.Label!=""{m.Label=ptr(r.Label)}
 if r.Description!=""&&!strings.Contains(r.Description,"@ui "){m.Description=ptr(r.Description)}
 if r.Confirm||executor.Risk(r.Name)!=""{m.Confirm=ptr(true)}
 if strings.HasPrefix(r.Name,"options-")||strings.HasPrefix(r.Name,"parameter-"){m.Hidden=ptr(true)}
 for _,p:=range r.Params{m.Parameters[p.Name]=ExportParam(p)}
 return m
}
func ValidVirtual(r model.Recipe,p config.Parameter)bool{
 if p.Flag==nil||!model.ValidUIFlag.MatchString(*p.Flag){return false}
 for _,v:=range r.Params{if v.Kind=="star"{return true}};return false
}
func Reconcile(c *config.Config,rs []model.Recipe,prune bool)(changes,issues []string){
 native:=map[string]model.Recipe{};for _,r:=range rs{if _,ok:=native[r.Name];!ok{native[r.Name]=r}}
 names:=[]string{};for n:=range native{names=append(names,n)};sort.Strings(names)
 for _,n:=range names{r:=native[n];m,ok:=c.Recipes[n]
 if !ok{m=ExportRecipe(r);changes=append(changes,"[ADD] recipe: "+n)}else{
  if m.Parameters==nil{m.Parameters=map[string]config.Parameter{}}
  params:=map[string]bool{}
  for _,p:=range r.Params{params[p.Name]=true;if _,ok:=m.Parameters[p.Name];!ok{m.Parameters[p.Name]=ExportParam(p);changes=append(changes,"[ADD] parameter: "+n+"."+p.Name)}}
  for p,v:=range m.Parameters{if !params[p]&&!ValidVirtual(r,v){if prune{delete(m.Parameters,p);changes=append(changes,"[REMOVE] parameter: "+n+"."+p)}else{issues=append(issues,"stale parameter: "+n+"."+p)}}}
 }
 c.Recipes[n]=m
 if m.Group!=nil{g:=*m.Group;if _,ok:=c.Groups[g];!ok{c.Groups[g]=config.Group{};changes=append(changes,"[ADD] group: "+g)}}
 }
 for n:=range c.Recipes{if _,ok:=native[n];!ok{if prune{delete(c.Recipes,n);changes=append(changes,"[REMOVE] recipe: "+n)}else{issues=append(issues,"stale recipe: "+n)}}}
 sort.Strings(changes);sort.Strings(issues);return
}
