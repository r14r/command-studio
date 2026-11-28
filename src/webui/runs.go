package webui
import("context";"encoding/json";"gopkg.in/yaml.v3";"crypto/sha256";"database/sql";"fmt";"os/exec";"net/http";"net/url";"io";"sort";"strings";"sync";"time";"github.com/r14r/command-studio/src/application";"github.com/r14r/command-studio/src/executor")
type StepResult struct{ID string `json:"id"`;Status string `json:"status"`;Error string `json:"error,omitempty"`;Attempts int `json:"attempts"`;Duration float64 `json:"duration"`;Progress *Progress `json:"progress,omitempty"`}
type Run struct{ID string `json:"id"`;Target string `json:"target"`;Workflow bool `json:"workflow"`;Status string `json:"status"`;Started time.Time `json:"started"`;Finished *time.Time `json:"finished,omitempty"`;Steps []StepResult `json:"steps"`;Output string `json:"output"`;Error string `json:"error,omitempty"`;Values map[string]string `json:"-"`;Fingerprint string `json:"-"`;Definition string `json:"-"`;cancel context.CancelFunc;log *limitBuffer}
type RunManager struct{mu sync.Mutex;runs map[string]*Run;active string;root string;db *sql.DB;initErr error; subscribers map[string]map[chan struct{}]struct{}}
func(m *RunManager) init(root string){m.mu.Lock();defer m.mu.Unlock();if m.runs!=nil{return};m.root=root;m.runs=map[string]*Run{};m.subscribers=map[string]map[chan struct{}]struct{}{};m.initErr=m.openHistory()}
func fingerprint(v any)string{b,_:=json.Marshal(v);return fmt.Sprintf("%x",sha256.Sum256(b))}
func(m *RunManager) snapshot(r *Run)Run{v:=*r;v.Steps=append([]StepResult(nil),r.Steps...);if r.log!=nil{v.Output=r.log.String()};return v}
func(m *RunManager) list()[]Run{m.mu.Lock();defer m.mu.Unlock();out:=[]Run{};for _,r:=range m.runs{out=append(out,m.snapshot(r))};sort.Slice(out,func(i,j int)bool{return out[i].Started.After(out[j].Started)});return out}
func(m *RunManager) get(id string)(Run,bool){m.mu.Lock();defer m.mu.Unlock();r,ok:=m.runs[id];if !ok{return Run{},false};return m.snapshot(r),true}
func(m *RunManager) stop(id string)bool{m.mu.Lock();defer m.mu.Unlock();r,ok:=m.runs[id];if !ok||r.cancel==nil{return false};r.cancel();return true}
func(s *Server) process(ctx context.Context,item application.Command,values map[string]string)(*exec.Cmd,error){
 item,e:=s.resolveValues(ctx,item,values);if e!=nil{return nil,e}
 for _,p:=range item.Parameters{if p.Provider!=""||p.Type=="select"{v,ok:=values[p.Name];if !ok{v=p.Default};if v!=""{valid:=false;for _,o:=range p.Options{if o==v{valid=true}};if !valid{return nil,fmt.Errorf("%s: invalid choice",p.Name)}}}}
 if item.Recipe!=nil{vs:=[]string{};for _,p:=range item.Recipe.Params{v,ok:=values[p.Name];if !ok{v=p.Initial()};vs=append(vs,v)};args,e:=executor.Arguments(*item.Recipe,vs);if e!=nil{return nil,e};return executor.Command(ctx,s.Root,s.Justfile,args...),nil}
 args,e:=s.Catalog.Arguments(item,values);if e!=nil{return nil,e};return executor.Process(ctx,s.Root,args[0],args[1:]...),nil
}
func(s *Server) start(target string,workflow bool,values map[string]string,confirmed bool,resume string)(string,error){return s.startContext(context.Background(),target,workflow,values,confirmed,resume,nil)}
func(s *Server) startContext(parent context.Context,target string,workflow bool,values map[string]string,confirmed bool,resume string,live io.Writer)(string,error){
 if values==nil{values=map[string]string{}}
 if e:=parent.Err();e!=nil{return "",e}
 if !confirmed{return "",fmt.Errorf("confirmation required")}
 var steps []application.Step;var layers [][]application.Step
 if workflow{w,ok:=s.Catalog.Workflows[target];if !ok{return "",fmt.Errorf("unknown workflow")};ps,e:=s.providers.Resolve(parent,w.Parameters,values);if e!=nil{return "",e};for _,p:=range ps{v,ok:=values[p.Name];if !ok{v=p.Default;values[p.Name]=v};if p.Required&&v==""{return "",fmt.Errorf("%s is required",p.Name)};if p.Type=="select"&&v!=""{valid:=false;for _,o:=range p.Options{if o==v{valid=true}};if !valid{return "",fmt.Errorf("%s: invalid choice",p.Name)}}};steps=w.Steps;layers,e=application.Layers(w);if e!=nil{return "",e}
 }else{if _,ok:=s.Catalog.Commands[target];!ok{return "",fmt.Errorf("unknown command")};steps=[]application.Step{{ID:"command",Command:target}};layers=[][]application.Step{steps}}
 m:=&s.manager;m.mu.Lock();defer m.mu.Unlock();if m.active!=""{return "",fmt.Errorf("another run is active")}
 if m.initErr!=nil{return "",m.initErr}
 definitionData,_:=yaml.Marshal(s.Catalog);definition:=fingerprint(string(definitionData));valueHash:=fingerprint(values)
 done:=map[string]bool{};if resume!=""{old,ok:=m.runs[resume];if !ok||old.Target!=target||!old.Workflow||old.Status=="running"||old.Status=="success"{return "",fmt.Errorf("invalid resume run")};if old.Fingerprint==""||old.Fingerprint!=valueHash||old.Definition!=definition{return "",fmt.Errorf("resume requires identical parameters and workflow definition")};for _,st:=range old.Steps{if st.Status=="success"||st.Status=="skipped"{done[st.ID]=true}}}
 ctx,cancel:=context.WithTimeout(parent,2*time.Hour);id:=NewID();if id==""{cancel();return "",fmt.Errorf("cannot allocate run ID")}
 r:=&Run{ID:id,Target:target,Workflow:workflow,Status:"running",Started:time.Now(),Values:values,Fingerprint:valueHash,Definition:definition,cancel:cancel,log:&limitBuffer{limit:1024*1024,live:live}}
 r.log.notify=func(){m.mu.Lock();defer m.mu.Unlock();m.notifyLocked(id)}
 for _,st:=range steps{status:="pending";if done[st.ID]{status="success"};r.Steps=append(r.Steps,StepResult{ID:st.ID,Status:status})};m.runs[id]=r;m.active=id;if e:=m.persist(r);e!=nil{delete(m.runs,id);m.active="";cancel();return "",e}
 go s.execute(ctx,r,layers,done)
 return id,nil
}
func(s *Server) execute(ctx context.Context,r *Run,layers [][]application.Step,done map[string]bool){
 m:=&s.manager;failed:=false
 for _,layer:=range layers{if ctx.Err()!=nil||failed{break};var wg sync.WaitGroup;var failuresMu sync.Mutex
 for _,st:=range layer{if done[st.ID]{continue};wg.Add(1);go func(st application.Step){defer wg.Done();if !s.executeStep(ctx,r,st){failuresMu.Lock();failed=true;failuresMu.Unlock()}}(st)};wg.Wait()}
 m.mu.Lock();defer m.mu.Unlock();cancelled:=ctx.Err()!=nil;r.cancel();r.cancel=nil;r.Output=r.log.String();r.log=nil;now:=time.Now();r.Finished=&now;r.Status="success";if failed{r.Status="failed"};if cancelled{r.Status="cancelled"};for i:=range r.Steps{if r.Steps[i].Status=="pending"{r.Steps[i].Status="blocked"}};m.active="";if e:=m.persist(r);e!=nil{r.Error=e.Error();r.Status="failed"};m.notifyLocked(r.ID)
}
func(s *Server) executeStep(ctx context.Context,r *Run,st application.Step)bool{
 m:=&s.manager;idx:=0;for i:=range r.Steps{if r.Steps[i].ID==st.ID{idx=i;break}}
 update:=func(status string,attempt int,e error,duration float64){m.mu.Lock();defer m.mu.Unlock();v:=&r.Steps[idx];v.Status=status;v.Attempts=attempt;v.Duration=duration;if e!=nil{v.Error=e.Error()}else{v.Error=""};if err:=m.persist(r);err!=nil{r.Error=err.Error()};m.notifyLocked(r.ID)}
 if st.When!=""{key:=strings.TrimSuffix(strings.TrimPrefix(st.When,"${params."),"}");if r.Values[key]!="true"{update("skipped",0,nil,0);return true}}
 values:=map[string]string{};item:=s.Catalog.Commands[st.Command];for _,p:=range item.Parameters{if v,ok:=r.Values[p.Name];ok{values[p.Name]=v}}
 for k,v:=range st.Values{if strings.HasPrefix(v,"${params.")&&strings.HasSuffix(v,"}"){v=r.Values[strings.TrimSuffix(strings.TrimPrefix(v,"${params."),"}")]};values[k]=v}
 start:=time.Now();var e error;for i:=0;i<=st.Retry;i++{if ctx.Err()!=nil{e=ctx.Err();break};update("running",i+1,nil,time.Since(start).Seconds());fmt.Fprintf(r.log,"\n[RUN] %s (attempt %d)\n",st.ID,i+1);if item.HTTP!=nil{e=s.runHTTP(ctx,item,values,r.log)}else{var cmd *exec.Cmd;cmd,e=s.process(ctx,item,values);if e==nil{progress:=&progressWriter{out:r.log,update:func(p Progress){m.mu.Lock();defer m.mu.Unlock();r.Steps[idx].Progress=&p;m.notifyLocked(r.ID)}};cmd.Stdout=progress;cmd.Stderr=r.log;e=cmd.Run()}};if e==nil&&ctx.Err()==nil{update("success",i+1,nil,time.Since(start).Seconds());return true};if ctx.Err()!=nil{e=ctx.Err();update("cancelled",i+1,e,time.Since(start).Seconds());return false}}
 status:="failed";if ctx.Err()!=nil{status="cancelled"};update(status,st.Retry+1,e,time.Since(start).Seconds());return false
}

func(s *Server) runHTTP(ctx context.Context,item application.Command,values map[string]string,out io.Writer)error{
 target:=item.HTTP.URL;query:=url.Values{};headers:=http.Header{};effective:=map[string]string{}
 for _,p:=range item.Parameters{v,ok:=values[p.Name];if !ok{v=p.Default};if p.Required&&v==""{return fmt.Errorf("%s required",p.Name)};if len(p.Options)>0&&v!=""{ok:=false;for _,o:=range p.Options{if o==v{ok=true}};if !ok{return fmt.Errorf("invalid choice %s",p.Name)}};effective[p.Name]=v}
 for _,field:=range item.HTTP.Fields{v:=effective[field.Name];switch field.In{case "path":target=strings.ReplaceAll(target,"{"+field.Name+"}",url.PathEscape(v));case "query":if v!=""{query.Set(field.Name,v)};case "header":if v!=""{switch strings.ToLower(field.Name){case "host","content-length","transfer-encoding","connection":return fmt.Errorf("unsupported header %s",field.Name)};headers.Set(field.Name,v)}}}
 if strings.ContainsAny(target,"{}"){return fmt.Errorf("unresolved path parameter")};u,e:=url.Parse(target);if e!=nil{return e};u.RawQuery=query.Encode()
 var body io.Reader;if item.HTTP.Body&&effective["body"]!=""{if !json.Valid([]byte(effective["body"])){return fmt.Errorf("invalid JSON request body")};body=strings.NewReader(effective["body"]);headers.Set("Content-Type","application/json")}
 req,e:=http.NewRequestWithContext(ctx,item.HTTP.Method,u.String(),body);if e!=nil{return e};req.Header=headers;client:=&http.Client{Timeout:30*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}};resp,e:=client.Do(req);if e!=nil{return e};defer resp.Body.Close();fmt.Fprintln(out,resp.Status);_,e=io.Copy(out,io.LimitReader(resp.Body,1024*1024));if e!=nil{return e};if resp.StatusCode>=300{return fmt.Errorf("HTTP %s",resp.Status)};return nil
}


// Cancel the owned active run and wait for its terminal state and history write.
func(m *RunManager)cancelAndWait(){
 m.mu.Lock();id:=m.active;if r:=m.runs[id];r!=nil&&r.cancel!=nil{r.cancel()};m.mu.Unlock()
 deadline:=time.NewTimer(10*time.Second);defer deadline.Stop()
 tick:=time.NewTicker(50*time.Millisecond);defer tick.Stop()
 for{m.mu.Lock();active:=m.active!="";m.mu.Unlock();if !active{return};select{case <-deadline.C:return;case <-tick.C:}}
}
