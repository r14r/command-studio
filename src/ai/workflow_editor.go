package ai
import(
 "encoding/json"
 "fmt"
 "net/http"
 "strings"
 "github.com/r14r/command-studio/src/application"
 "github.com/r14r/command-studio/src/migration"
 "github.com/r14r/command-studio/src/webui"
 "gopkg.in/yaml.v3"
)
type editorRequest struct{
 ID string `json:"id"`
 Revision string `json:"revision"`
 Create bool `json:"create"`
 Workflow application.Workflow `json:"workflow"`
 Steps []editorStep `json:"steps"`
 Values map[string]string `json:"values"`
}
type editorStep struct{
 application.Step
 Mappings map[string]string `json:"mappings"`
 Executable string `json:"executable"`
 Args []string `json:"args"`
 Parameters []application.Parameter `json:"parameters"`
}
func localWorkflows(data []byte)(map[string]application.Workflow,error){c,e:=application.Decode(data);if e!=nil{return nil,e};return c.Workflows,nil}
func(a *Admin)registerEditor(mux *http.ServeMux){
 respond:=func(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
 fail:=func(w http.ResponseWriter,e error,code int){w.Header().Set("Content-Type","application/json");w.WriteHeader(code);respond(w,map[string]string{"error":e.Error()})}
 mux.HandleFunc("GET /api/editor",func(w http.ResponseWriter,r *http.Request){
 a.workflowMu.Lock();defer a.workflowMu.Unlock()
 path,snap,_,c,e:=a.workflowProject();if e!=nil{fail(w,e,400);return}
 local,e:=localWorkflows(snap.Data);if e!=nil{fail(w,e,400);return}
 type detail struct{Workflow application.Workflow `json:"workflow"`;Steps []editorStep `json:"steps"`;Editable bool `json:"editable"`}
 items:=map[string]detail{}
 for id,wf:=range c.Workflows{raw,ok:=local[id];if ok{wf=raw};d:=detail{Workflow:wf,Editable:ok};for _,st:=range wf.Steps{d.Steps=append(d.Steps,editorStep{Step:st,Mappings:st.Values})};items[id]=d}
 respond(w,map[string]any{"path":path,"revision":workflowRevision(snap),"commands":c.List(),"parameters":c.Parameters,"providers":c.Providers,"workflows":items})
 })
 for _,action:=range []string{"save","delete","test"}{action:=action;mux.HandleFunc("POST /api/editor/"+action,func(w http.ResponseWriter,r *http.Request){
 var req editorRequest;d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,256<<10));d.DisallowUnknownFields();if e:=d.Decode(&req);e!=nil{fail(w,e,400);return}
 a.workflowMu.Lock();defer a.workflowMu.Unlock()
 path,snap,_,c,e:=a.workflowProject();if e!=nil{fail(w,e,400);return}
 if req.Revision!=workflowRevision(snap){fail(w,fmt.Errorf("configuration changed; reload"),409);return}
 local,e:=localWorkflows(snap.Data);if e!=nil{fail(w,e,400);return}
 if action=="test"{
 if e=c.PrepareWorkflows();e!=nil{fail(w,e,400);return}
 jf,_,e:=a.Discover();if e!=nil{fail(w,e,400);return}
 f,ok:=w.(http.Flusher);if !ok{fail(w,fmt.Errorf("stream unavailable"),500);return}
 w.Header().Set("Content-Type","text/plain; charset=utf-8");w.WriteHeader(200);f.Flush()
 srv:=&webui.Server{Root:a.ProjectRoot,Justfile:jf,Catalog:c}
 e=srv.RunCLI(r.Context(),req.ID,true,req.Values,flushWriter{w,f});if e!=nil{fmt.Fprintln(w,"[TEST FAILED]",e)}else{fmt.Fprintln(w,"[TEST PASSED]")};f.Flush();return
 }
 _,exists:=local[req.ID];_,anyExists:=c.Workflows[req.ID]
 if !workflowID.MatchString(req.ID)||(!exists&&anyExists)||(action=="delete"&&!exists)||(action=="save"&&req.Create==exists){fail(w,fmt.Errorf("invalid ID, imported workflow or create/edit conflict"),400);return}
 var doc yaml.Node;if e=yaml.Unmarshal(snap.Data,&doc);e!=nil{fail(w,e,400);return};root:=doc.Content[0]
 if action=="delete"{deleteYAML(root,"workflows",req.ID)}else{
 wf:=req.Workflow;wf.ID=req.ID;wf.Steps=nil
 if strings.TrimSpace(wf.Label)==""{fail(w,fmt.Errorf("workflow title required"),400);return}
 for _,st:=range req.Steps{
 st.Step.Values=st.Mappings
 if st.Executable!=""{
 if !workflowID.MatchString(st.ID)||strings.ContainsAny(st.Executable,"\x00\r\n"){fail(w,fmt.Errorf("invalid executable or step ID"),400);return}
 id:="admin-"+req.ID+"-"+st.ID
 if _,ok:=c.Commands[id];ok{fail(w,fmt.Errorf("command %s already exists; select it instead or use another step ID",id),400);return}
 app:=application.Application{Executable:[]string{st.Executable}}
 cmd:=application.Command{ID:id,Application:id,Label:st.Label,Group:"Workflow commands",Args:st.Args,Parameters:st.Parameters}
 if c.Applications==nil{c.Applications=map[string]application.Application{}};if c.Commands==nil{c.Commands=map[string]application.Command{}}
 c.Applications[id]=app;c.Commands[id]=cmd
 if e=addYAML(root,"applications",id,app);e!=nil{fail(w,e,400);return};if e=addYAML(root,"commands",id,cmd);e!=nil{fail(w,e,400);return};st.Step.Command=id
 }
 wf.Steps=append(wf.Steps,st.Step)
 }
 if c.Workflows==nil{c.Workflows=map[string]application.Workflow{}};c.Workflows[req.ID]=wf
 if e=c.ValidateProviders();e==nil{e=c.PrepareWorkflows()};if e!=nil{fail(w,e,400);return}
 deleteYAML(root,"workflows",req.ID);if e=addYAML(root,"workflows",req.ID,wf);e!=nil{fail(w,e,400);return}
 }
 out,e:=yaml.Marshal(&doc);if e==nil{_,e=application.Decode(out)};if e==nil{e=migration.Save(path,snap,out)};if e!=nil{fail(w,e,400);return};respond(w,map[string]string{"result":"Saved"})
 })}
}
func deleteYAML(root *yaml.Node,section,id string){for i:=0;i<len(root.Content);i+=2{if root.Content[i].Value!=section{continue};n:=root.Content[i+1];for j:=0;j<len(n.Content);j+=2{if n.Content[j].Value==id{n.Content=append(n.Content[:j],n.Content[j+2:]...);return}}}}
type flushWriter struct{w http.ResponseWriter;f http.Flusher}
func(w flushWriter)Write(p []byte)(int,error){n,e:=w.w.Write(p);w.f.Flush();return n,e}
