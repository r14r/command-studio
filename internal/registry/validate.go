package registry
import("sort";"path/filepath";"strconv";"math";"github.com/r14r/command-studio/internal/config";"github.com/r14r/command-studio/internal/model";"github.com/r14r/command-studio/internal/resolver")
func Validate(c *config.Config,rs []model.Recipe)[]string{
 var issues []string;known:=map[string]bool{};for _,r:=range rs{known[r.Name]=true}
 if c.Studio.Window.Width<0||c.Studio.Window.Height<0{issues=append(issues,"window dimensions must be non-negative")}
 switch c.Studio.Theme{case "","system","light","dark":default:issues=append(issues,"unknown studio theme "+c.Studio.Theme)}
 for n,g:=range c.Groups{if g.Icon!=""&&!model.ValidIcon(g.Icon){issues=append(issues,"group "+n+": unknown icon "+g.Icon)}}
 for p:=range c.Patterns{if _,e:=filepath.Match(p,"");e!=nil{issues=append(issues,"invalid pattern: "+p)}}
 for _,r:=range Apply(rs,c){
  if r.Icon!=""&&!model.ValidIcon(r.Icon){issues=append(issues,r.Name+": unknown icon "+r.Icon)}
  for _,p:=range r.Params{u:=p.UI;prefix:=r.Name+"."+p.Name+": "
   switch u.Type{case "","text","password","number","path","select","checkbox":default:issues=append(issues,prefix+"unknown type "+u.Type)}
   if u.Source!=""&&(!known[u.Source]||!resolver.SourceNamePattern.MatchString(u.Source)||u.Source==r.Name||len(u.Options)>0){issues=append(issues,prefix+"invalid source "+u.Source)}
   for _,b:=range []string{u.Min,u.Max}{if b!=""{v,e:=strconv.ParseFloat(b,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){issues=append(issues,prefix+"invalid bound "+b)}}}
   if u.Min!=""&&u.Max!=""{a,_:=strconv.ParseFloat(u.Min,64);b,_:=strconv.ParseFloat(u.Max,64);if a>b{issues=append(issues,prefix+"min exceeds max")}}
   if u.Type=="select"&&u.Source==""&&len(u.Options)==0{issues=append(issues,prefix+"select requires options or source")}
   if u.HasDefault{if e:=p.Validate(u.Default);e!=nil{issues=append(issues,prefix+e.Error())}}
  }
 }
 sort.Strings(issues);return issues
}
