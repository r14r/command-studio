package migration
import("fmt";"bytes";"regexp";"sort";"strings";"github.com/r14r/command-studio/internal/model";"github.com/r14r/command-studio/internal/resolver";"github.com/r14r/command-studio/internal/executor")
type uiMetadata struct {
 Group, Label, Description, Icon string
 Confirm bool
 Params map[string]model.UIParam
}
type sourceRecipe struct {
 start int
 meta uiMetadata
}
var sourceHeader = regexp.MustCompile("^(?:@)?([A-Za-z_][A-Za-z0-9_-]*)(?:[ \\t]+[^:]*)?:")
var metaToken = regexp.MustCompile("(?:[^\\s\"']|\"[^\"]*\"|'[^']*')+")

// Only simple root-level headers are annotated. The Just JSON dump remains
// authoritative for actual recipes, aliases, modules and executable parameters.
func sourceRecipes(lines []string) map[string]sourceRecipe {
 out:=map[string]sourceRecipe{}
 start:=-1
 for i,line:=range lines {
  line=strings.TrimSuffix(line,"\r")
  if strings.HasPrefix(line,"#") || strings.HasPrefix(line,"[") {
   if start<0 {start=i}; continue
  }
  if line=="" || strings.TrimSpace(line)=="" {start=-1;continue}
  m:=sourceHeader.FindStringSubmatch(line)
  if m!=nil && !strings.Contains(line,":=") {
   at:=start;if at<0{at=i}
   md:=uiMetadata{Params:map[string]model.UIParam{}}
   for _,comment:=range lines[at:i] {
    s:=strings.TrimSpace(strings.TrimPrefix(comment,"#"))
    if !strings.HasPrefix(s,"@ui "){continue}
    key,value,_:=strings.Cut(strings.TrimSpace(strings.TrimPrefix(s,"@ui "))," ")
    value=strings.TrimSpace(value)
    switch key {
    case "group":md.Group=value
    case "label":md.Label=value
    case "icon":md.Icon=value
    case "description":md.Description=value
    case "confirm":md.Confirm=true
    case "param":
     tokens:=metaToken.FindAllString(value,-1);if len(tokens)==0{continue}
     a:=md.Params[tokens[0]]
     for _,tok:=range tokens[1:] {
      k,v,ok:=strings.Cut(tok,"=");if !ok{if tok=="required"{a.Required=true};continue}
      v=strings.Trim(v,"\"'")
      switch k {
      case "label":a.Label=strings.ReplaceAll(v,"_"," ")
      case "description":a.Description=strings.ReplaceAll(v,"_"," ")
      case "type":a.Type=v
      case "default":a.Default=v;a.HasDefault=true
      case "min":a.Min=v
      case "max":a.Max=v
      case "options":a.Options=strings.Split(v,"|")
      case "source":a.Source=v
      case "flag":a.FlagName=v
      }
     }
     md.Params[tokens[0]]=a
    }
   }
   out[m[1]]=sourceRecipe{at,md}
  }
  start=-1
 }
 return out
}
func ApplyMetadata(rs []model.Recipe, data []byte) []model.Recipe {
 rs=append([]model.Recipe(nil),rs...)
 src:=sourceRecipes(strings.Split(string(data),"\n"))
 for i:=range rs {
  r:=&rs[i]; s,ok:=src[r.Name];if !ok{continue};m:=s.meta
  if m.Group!=""{r.Group=m.Group};r.Label=m.Label;r.Icon=m.Icon
  if m.Description!=""{r.Description=m.Description};r.Confirm=m.Confirm
  r.Params=append([]model.Parameter(nil),r.Params...)
  for j:=range r.Params{r.Params[j].UI=m.Params[r.Params[j].Name]}
  // UI-only selectors are supported only by recipes with a variadic *options
  // parameter. They are translated into explicit CLI flags when executed.
  variadic:=false;existing:=map[string]bool{}
  for _,p:=range r.Params{existing[p.Name]=true;if p.Kind=="star"{variadic=true}}
  if variadic{
   names:=[]string{}
   for name,ui:=range m.Params{
    if !existing[name]&&ui.FlagName!=""&&model.ValidUIFlag.MatchString(ui.FlagName){names=append(names,name)}
   }
   sort.Strings(names)
   for _,name:=range names{r.Params=append(r.Params,model.Parameter{Name:name,UI:m.Params[name],UIOnly:true})}
  }
 }
 // Recipes with multiple native groups collapse when explicit metadata overrides them.
 seen:=map[string]bool{};out:=rs[:0]
 for _,r:=range rs {key:=r.Group+"\x00"+r.Name;if !seen[key]{seen[key]=true;out=append(out,r)}}
 return out
}

func LegacyAnnotate(data []byte,rs []model.Recipe)([]byte,int){
 newline:="\n";if bytes.Contains(data,[]byte("\r\n")){newline="\r\n"}
 lines:=strings.Split(string(data),newline);src:=sourceRecipes(lines)
 inserts:=map[int][]string{};seen:=map[string]bool{}
 for _,r:=range rs{
  s,ok:=src[r.Name];if !ok||seen[r.Name]{continue};seen[r.Name]=true;m:=s.meta
  var add []string
  g:=m.Group;if g==""{g=r.Group;if g==""||g=="Ungrouped"{g=resolver.Group(r.Name)};add=append(add,"# @ui group "+g)}
  if m.Icon==""{r.Group=g;add=append(add,"# @ui icon "+r.IconID())}
  if m.Label==""{label:=strings.ReplaceAll(strings.ReplaceAll(r.Name,"-"," "),"_"," ");if len(label)>0{label=strings.ToUpper(label[:1])+label[1:]};add=append(add,"# @ui label "+label)}
  if m.Description==""{d:=r.Description;if d==""||strings.Contains(d,"@ui "){d="Run the "+r.Name+" recipe."};d=strings.Join(strings.Fields(d)," ");add=append(add,"# @ui description "+d)}
  if !m.Confirm&&executor.Risk(r.Name)!=""{add=append(add,"# @ui confirm")}
  for _,p:=range r.Params{
   if _,ok:=m.Params[p.Name];ok{continue}
   add=append(add,"# @ui param "+p.Name+" type="+resolver.Type(p)+" label="+strings.ReplaceAll(p.Name,"-","_"))
  }
  if len(add)>0{inserts[s.start]=add}
 }
 var out []string
 for i,line:=range lines{out=append(out,inserts[i]...);out=append(out,line)}
 return []byte(strings.Join(out,newline)),len(inserts)
}

// Strip removes only annotations attached to recipes present in the exported registry.
// Unknown annotations are rejected rather than silently discarded.
func Strip(data []byte, rs []model.Recipe)([]byte,error){
 lines:=strings.Split(string(data),"\n");src:=sourceRecipes(lines)
 known:=map[string]model.Recipe{};for _,r:=range rs{known[r.Name]=r}
 allowed:=map[int]bool{}
 for name,s:=range src{
  r,ok:=known[name];if !ok{continue}
  params:=map[string]bool{};for _,p:=range r.Params{params[p.Name]=true}
  for i:=s.start;i<len(lines)&&(strings.HasPrefix(lines[i],"#")||strings.HasPrefix(lines[i],"["));i++{
   line:=strings.TrimSuffix(lines[i],"\r")
   if !strings.HasPrefix(line,"# @ui "){continue}
   fields:=strings.Fields(strings.TrimPrefix(line,"# @ui "))
   if len(fields)==0{return nil,fmt.Errorf("empty annotation at line %d",i+1)}
   switch fields[0]{case "group","label","description","icon","confirm":
   case "param":if len(fields)<2||!params[fields[1]]{return nil,fmt.Errorf("unexported parameter annotation at line %d",i+1)}
    for _,token:=range metaToken.FindAllString(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(line,"# @ui ")),"param")),-1)[1:]{
     k,_,has:=strings.Cut(token,"=");if !has&&k=="required"{continue};switch k{case "type","label","description","default","min","max","options","source","flag":if !has{return nil,fmt.Errorf("invalid annotation at line %d",i+1)};default:return nil,fmt.Errorf("unknown annotation attribute at line %d",i+1)}
    }
   default:return nil,fmt.Errorf("unknown annotation at line %d",i+1)}
   allowed[i]=true
  }
 }
 kept:=make([]string,0,len(lines));for i,line:=range lines{if strings.HasPrefix(line,"# @ui ")&&!allowed[i]{return nil,fmt.Errorf("unassociated annotation on line %d",i+1)};if !allowed[i]{kept=append(kept,line)}}
 return []byte(strings.Join(kept,"\n")),nil
}
