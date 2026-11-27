package ai
import("context";"encoding/json";"fmt";"strings";"unicode";"sort";"github.com/r14r/command-studio/internal/config";"github.com/r14r/command-studio/internal/model")
type Item struct{ID string `json:"id"`;Description string `json:"description"`;Group string `json:"group"`;Parameters []string `json:"parameters"`}
type Assignment struct{ID string `json:"id"`;Group string `json:"group"`;Subgroup string `json:"subgroup"`;Label string `json:"label"`;Icon string `json:"icon"`}
func safeName(s string,max int)bool{if strings.TrimSpace(s)!=s||len(s)==0||len(s)>max{return false};for _,r:=range s{if unicode.IsControl(r)||r=='/'||r=='\\'{return false}};return true}
func clip(s string,n int)string{r:=[]rune(s);if len(r)>n{return string(r[:n])};return s}
func Classify(ctx context.Context,p Provider,rs []model.Recipe,c *config.Config,eligible map[string]bool)([]Assignment,error){
 items:=[]Item{};for _,r:=range rs{if r.Hidden||strings.HasPrefix(r.Name,"options-")||strings.HasPrefix(r.Name,"parameter-"){continue};item:=Item{ID:r.Name,Description:clip(r.Description,160),Group:r.Group};if m,ok:=c.Recipes[r.Name];ok&&m.Group!=nil{item.Group=*m.Group};for _,v:=range r.Params{item.Parameters=append(item.Parameters,v.Name)};items=append(items,item)}
 sort.Slice(items,func(i,j int)bool{return items[i].ID<items[j].ID})
 groups:=[]string{};for g:=range c.Groups{groups=append(groups,g)};sort.Strings(groups)
 out:=[]Assignment{}
 for i:=0;i<len(items);i+=8{end:=i+8;if end>len(items){end=len(items)};batch:=[]Item{};allowed:=map[string]bool{};for _,v:=range items[i:end]{if eligible[v.ID]{batch=append(batch,v);allowed[v.ID]=true}};if len(batch)==0{continue}
  contextNames:=[]string{};for _,v:=range items{contextNames=append(contextNames,v.ID)};inventory:=clip(strings.Join(contextNames,", "),1500)
  payload,_:=json.Marshal(map[string]any{"inventory":inventory,"existing_groups":groups,"commands":batch})
  prompt:="Choose concise consistent groups and optional subgroups for the supplied commands. Reuse existing groups where appropriate. Return exactly one assignment per supplied command, no other IDs. JSON format: {\"assignments\":[{\"id\":\"exact command id\",\"group\":\"Docker\",\"subgroup\":\"Lifecycle\",\"label\":\"Build images\",\"icon\":\"hammer\"}]}. Use icons terminal, package, hammer, flask-conical, clipboard-check, activity, trash-2, download, upload, tag, monitor, list, settings, square, refresh-cw, archive, play. Input data: "+string(payload)
  raw,e:=p.Generate(ctx,prompt);if e!=nil{return nil,e};var response struct{Assignments []Assignment `json:"assignments"`};if e=json.Unmarshal([]byte(raw),&response);e!=nil{return nil,fmt.Errorf("invalid AI response: %w",e)};seen:=map[string]bool{}
  for _,a:=range response.Assignments{if !allowed[a.ID]||seen[a.ID]||!safeName(a.Group,60)||a.Subgroup!=""&&!safeName(a.Subgroup,60)||!safeName(a.Label,120)||!model.ValidIcon(a.Icon){return nil,fmt.Errorf("invalid assignment for %q",a.ID)};seen[a.ID]=true;out=append(out,a);if !contains(groups,a.Group){groups=append(groups,a.Group)}}
  if len(seen)!=len(allowed){return nil,fmt.Errorf("AI response omitted commands")}
 }
 return out,nil
}
func contains(items []string,s string)bool{for _,v:=range items{if v==s{return true}};return false}
func Apply(c *config.Config,as []Assignment,accept func(string)bool)[]string{
 var changes []string;for _,a:=range as{m,ok:=c.Recipes[a.ID];if !ok||m.Hidden!=nil&&*m.Hidden{continue};group:=a.Group;if a.Subgroup!=""{group+=" / "+a.Subgroup};change:=fmt.Sprintf("[AI] %s -> %s (%s)",a.ID,group,a.Label);if accept!=nil&&!accept(change){continue};m.Group=&group;label,icon:=a.Label,a.Icon;m.Label=&label;m.Icon=&icon;c.Recipes[a.ID]=m;if c.Groups==nil{c.Groups=map[string]config.Group{}};if _,ok:=c.Groups[group];!ok{c.Groups[group]=config.Group{}};changes=append(changes,change)};return changes
}
