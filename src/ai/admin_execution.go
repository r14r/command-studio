package ai
import("encoding/json";"fmt";"net/http";"github.com/r14r/command-studio/src/webui")
func(a *Admin)registerExecution(mux *http.ServeMux){
 for _,action:=range []string{"target","parameters","run"}{action:=action;mux.HandleFunc("POST /api/editor/execution/"+action,func(w http.ResponseWriter,r *http.Request){
 fail:=func(e error,code int){w.Header().Set("Content-Type","application/json");w.WriteHeader(code);json.NewEncoder(w).Encode(map[string]string{"error":e.Error()})}
 var req struct{ID string `json:"id"`;Revision string `json:"revision"`;Values map[string]string `json:"values"`}
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,256<<10));d.DisallowUnknownFields();if e:=d.Decode(&req);e!=nil{fail(e,400);return}
 if !a.workflowMu.TryLock(){fail(fmt.Errorf("another workflow operation is active"),409);return};defer a.workflowMu.Unlock()
 _,snap,rs,c,e:=a.workflowProject();if e!=nil{fail(e,400);return};if req.Revision!=workflowRevision(snap){fail(fmt.Errorf("configuration changed; reload"),409);return}
 if e=c.PrepareWorkflows();e!=nil{fail(e,400);return}
 jf,_,e:=a.Discover();if e!=nil{fail(e,400);return};s:=&webui.Server{Root:a.ProjectRoot,Justfile:jf,Catalog:c,Recipes:rs}
 if action!="run"{var result any;if action=="target"{result,e=s.WorkflowTarget(req.ID)}else{result,e=s.WorkflowParameters(r.Context(),req.ID,req.Values)};if e!=nil{fail(e,400);return};w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(result);return}
 f,ok:=w.(http.Flusher);if !ok{fail(fmt.Errorf("stream unavailable"),500);return};w.Header().Set("Content-Type","application/x-ndjson");w.WriteHeader(200);f.Flush();enc:=json.NewEncoder(w)
 e=s.RunWorkflowSnapshots(r.Context(),req.ID,req.Values,func(run webui.Run)error{e:=enc.Encode(map[string]any{"run":run});f.Flush();return e});if e!=nil&&r.Context().Err()==nil{_ = enc.Encode(map[string]string{"error":e.Error()});f.Flush()}
 })}
}
