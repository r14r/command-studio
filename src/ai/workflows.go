package ai

import (
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "net/http"
 "regexp"
 "strings"
 "github.com/r14r/command-studio/src/application"
 "github.com/r14r/command-studio/src/config"
 "github.com/r14r/command-studio/src/migration"
 "github.com/r14r/command-studio/src/model"
 "github.com/r14r/command-studio/src/registry"
 "gopkg.in/yaml.v3"
)

var workflowID=regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)
type workflowParam struct {
 Name string `json:"name"`
 Label string `json:"label"`
 Type string `json:"type"`
 Default string `json:"default"`
 Required bool `json:"required"`
 Options []string `json:"options"`
 Source string `json:"source"`
 Ref string `json:"ref"`
}
type workflowStep struct{
 ID string `json:"id"`
 Command string `json:"command"`
 DependsOn []string `json:"depends_on"`
 Values map[string]string `json:"values"`
 Retry int `json:"retry"`
 When string `json:"when"`
}
type workflowRequest struct{
 ID string `json:"id"`
 Label string `json:"label"`
 Description string `json:"description"`
 Parallel bool `json:"parallel"`
 Parameters []workflowParam `json:"parameters"`
 Steps []workflowStep `json:"steps"`
 Revision string `json:"revision"`
}
func workflowRevision(s migration.Snapshot)string{return fmt.Sprintf("%x",sha256.Sum256(s.Data))}
func (a *Admin) workflowProject()(string,migration.Snapshot,[]model.Recipe,*application.Catalog,error){
 if a.Discover==nil{return "",migration.Snapshot{},nil,nil,fmt.Errorf("no project configured")}
 path:=config.CatalogPath(a.ProjectRoot);snap,e:=migration.Capture(path);if e!=nil{return path,snap,nil,nil,e}
 if !snap.Exists{return path,snap,nil,nil,fmt.Errorf("studio.yaml missing; run command-studio migrate first")}
 _,rs,e:=a.Discover();if e!=nil{return path,snap,nil,nil,e}
 cfg,e:=config.Read(path);if e!=nil{return path,snap,nil,nil,e};if cfg==nil{return path,snap,nil,nil,fmt.Errorf("configuration disappeared")}
 rs=registry.Apply(rs,cfg)
 catalog,e:=application.LoadFile(a.ProjectRoot,path);if e!=nil{return path,snap,nil,nil,e};catalog.AddRecipes(rs)
 return path,snap,rs,catalog,nil
}
func (a *Admin)registerWorkflows(mux *http.ServeMux){
 reply:=func(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
 fail:=func(w http.ResponseWriter,e error,code int){w.Header().Set("Content-Type","application/json");w.WriteHeader(code);reply(w,map[string]string{"error":e.Error()})}
 mux.HandleFunc("GET /api/workflow-project",func(w http.ResponseWriter,r *http.Request){
  a.workflowMu.Lock();defer a.workflowMu.Unlock()
  path,snap,rs,c,e:=a.workflowProject();if e!=nil{fail(w,e,400);return}
  sources:=[]string{};for _,v:=range rs{if strings.HasPrefix(v.Name,"options-")&&len(v.Params)==0{sources=append(sources,v.Name)}}
  reply(w,map[string]any{"root":a.ProjectRoot,"path":path,"revision":workflowRevision(snap),"commands":c.List(),"sources":sources,"parameters":c.Parameters,"workflows":c.Workflows})
 })
 mux.HandleFunc("POST /api/workflows",func(w http.ResponseWriter,r *http.Request){
  a.workflowMu.Lock();defer a.workflowMu.Unlock()
  var req workflowRequest;d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,256<<10));d.DisallowUnknownFields();if e:=d.Decode(&req);e!=nil{fail(w,e,400);return}
  path,snap,rs,c,e:=a.workflowProject();if e!=nil{fail(w,e,400);return};if req.Revision!=workflowRevision(snap){fail(w,fmt.Errorf("studio.yaml changed; reload project"),409);return}
  data,e:=appendWorkflow(snap.Data,c,rs,req);if e!=nil{fail(w,e,400);return}
  if e=migration.Save(path,snap,data);e!=nil{fail(w,e,409);return}
  reply(w,map[string]string{"result":"Workflow saved","path":path})
 })
}
func appendWorkflow(data []byte,c *application.Catalog,rs []model.Recipe,req workflowRequest)([]byte,error){
 if !workflowID.MatchString(req.ID)||strings.TrimSpace(req.Label)==""{return nil,fmt.Errorf("workflow ID and label required")}
 if _,ok:=c.Workflows[req.ID];ok{return nil,fmt.Errorf("workflow ID already exists")}
 if c.Workflows==nil{c.Workflows=map[string]application.Workflow{}};if c.Providers==nil{c.Providers=map[string]application.Provider{}}
 allowedSources:=map[string]bool{};for _,r:=range rs{if strings.HasPrefix(r.Name,"options-")&&len(r.Params)==0{allowedSources[r.Name]=true}}
 w:=application.Workflow{Label:req.Label,Description:req.Description,Parallel:req.Parallel}
 created:=map[string]application.Provider{}
 for _,p:=range req.Parameters{
  if p.Ref!=""{if _,ok:=c.Parameters[p.Ref];!ok{return nil,fmt.Errorf("unknown parameter reference %s",p.Ref)};w.Parameters=append(w.Parameters,application.Parameter{Ref:p.Ref});continue}
  if !workflowID.MatchString(p.Name){return nil,fmt.Errorf("invalid parameter name %q",p.Name)}
  switch p.Type{case "text","number","path","file","checkbox","select","password":default:return nil,fmt.Errorf("invalid parameter type")}
  param:=application.Parameter{Name:p.Name,Label:p.Label,Type:p.Type,Default:p.Default,Required:p.Required,Options:p.Options}
  if p.Source!=""{if p.Type!="select"||len(p.Options)>0||!allowedSources[p.Source]{return nil,fmt.Errorf("invalid options source for %s",p.Name)};id:="workflow-"+req.ID+"-"+p.Name;if _,ok:=c.Providers[id];ok{return nil,fmt.Errorf("provider %s exists",id)};provider:=application.Provider{Type:"command",Application:"just",Args:[]string{p.Source},Format:"lines"};created[id]=provider;c.Providers[id]=provider;param.Provider=id}
  if p.Type=="select"&&p.Source==""&&len(p.Options)==0{return nil,fmt.Errorf("select %s needs options",p.Name)}
  w.Parameters=append(w.Parameters,param)
 }
 expanded,e:=c.Expand(w.Parameters);if e!=nil{return nil,e};known:=map[string]application.Parameter{};for _,p:=range expanded{known[p.Name]=p}
 for _,st:=range req.Steps{
  cmd,ok:=c.Commands[st.Command];if !ok{return nil,fmt.Errorf("unknown command %s",st.Command)}
  if !workflowID.MatchString(st.ID){return nil,fmt.Errorf("invalid step ID")}
  if st.When!=""{p,ok:=known[st.When];if !ok||p.Type!="checkbox"{return nil,fmt.Errorf("condition must reference checkbox")}}
  allowed:=map[string]bool{};for _,p:=range cmd.Parameters{allowed[p.Name]=true;if p.Required&&p.Default==""{_,mapped:=st.Values[p.Name];_,shared:=known[p.Name];if !mapped&&!shared{return nil,fmt.Errorf("step %s requires parameter %s; add a workflow parameter or mapping",st.ID,p.Name)}}}
  for k,v:=range st.Values{if !allowed[k]{return nil,fmt.Errorf("unknown command parameter %s",k)};if strings.HasPrefix(v,"${params.")&&strings.HasSuffix(v,"}"){name:=strings.TrimSuffix(strings.TrimPrefix(v,"${params."),"}");if _,ok:=known[name];!ok{return nil,fmt.Errorf("unknown workflow parameter %s",name)}}}
  when:="";if st.When!=""{when="${params."+st.When+"}"}
  w.Steps=append(w.Steps,application.Step{ID:st.ID,Command:st.Command,DependsOn:st.DependsOn,Retry:st.Retry,When:when,Values:st.Values})
 }
 c.Workflows[req.ID]=w;if e=c.ValidateProviders();e!=nil{return nil,e};if e=c.PrepareWorkflows();e!=nil{return nil,e}
 // Edit only the relevant YAML mapping nodes, retaining other sections and comments.
 var doc yaml.Node;if e=yaml.Unmarshal(data,&doc);e!=nil{return nil,e};if len(doc.Content)!=1||doc.Content[0].Kind!=yaml.MappingNode{return nil,fmt.Errorf("expected mapping")}
 root:=doc.Content[0];if e=addYAML(root,"workflows",req.ID,w);e!=nil{return nil,e}
 for id,p:=range created{if e=addYAML(root,"providers",id,p);e!=nil{return nil,e}}
 out,e:=yaml.Marshal(&doc);if e!=nil{return nil,e};if _,e=application.Decode(out);e!=nil{return nil,e};return out,nil
}
func addYAML(root *yaml.Node,section,id string,v any)error{
 var target *yaml.Node;for i:=0;i<len(root.Content);i+=2{if root.Content[i].Value==section{target=root.Content[i+1];break}}
 if target==nil{target=&yaml.Node{Kind:yaml.MappingNode,Tag:"!!map"};root.Content=append(root.Content,&yaml.Node{Kind:yaml.ScalarNode,Tag:"!!str",Value:section},target)}
 if target.Kind!=yaml.MappingNode{return fmt.Errorf("%s must be a mapping",section)}
 var value yaml.Node;if e:=value.Encode(v);e!=nil{return e}
 target.Content=append(target.Content,&yaml.Node{Kind:yaml.ScalarNode,Tag:"!!str",Value:id},&value);return nil
}
