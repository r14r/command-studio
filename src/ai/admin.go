package ai
import("github.com/r14r/command-studio/src/model";"github.com/r14r/command-studio/src/browser";"context";"github.com/r14r/command-studio/src/webui";"embed";"encoding/json";"fmt";"net";"net/http";"os";"strings";"sync";"time")
//go:embed admin.html
var adminAssets embed.FS
type DownloadState struct{ID string `json:"id"`;Status string `json:"status"`;Error string `json:"error,omitempty"`;Bytes int64 `json:"bytes"`;Total int64 `json:"total"`}
type Admin struct{Dir string;ProjectRoot string;Discover func()(string,[]model.Recipe,error);catalogMu sync.Mutex;workflowMu sync.Mutex;testMu sync.Mutex;mu sync.Mutex;download DownloadState;cancel context.CancelFunc}
func(a *Admin)Handler()http.Handler{
 mux:=http.NewServeMux()
 reply:=func(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
 fail:=func(w http.ResponseWriter,e error){w.WriteHeader(400);reply(w,map[string]string{"error":e.Error()})}
 decode:=func(w http.ResponseWriter,r *http.Request,v any)error{d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,65536));d.DisallowUnknownFields();return d.Decode(v)}
 mux.HandleFunc("GET /",func(w http.ResponseWriter,r *http.Request){if r.URL.Path=="/"&&webui.HasFrontend(){webui.Frontend().ServeHTTP(w,r);return};if r.URL.Path!="/"{http.NotFound(w,r);return};b,_:=adminAssets.ReadFile("admin.html");w.Header().Set("Content-Type","text/html; charset=utf-8");w.Write(b)})
 mux.Handle("GET /assets/",webui.Frontend())
 mux.HandleFunc("GET /api/admin-mode",func(w http.ResponseWriter,r *http.Request){reply(w,map[string]bool{"admin":true})})
 a.registerCatalog(mux)
 a.registerWorkflows(mux)
 a.registerEditor(mux)
 a.registerExecution(mux)
 mux.HandleFunc("POST /api/upload",func(w http.ResponseWriter,r *http.Request){if a.ProjectRoot==""{http.Error(w,"no project",400);return};(&webui.Server{Root:a.ProjectRoot}).Upload(w,r)})
 mux.HandleFunc("GET /api/settings",func(w http.ResponseWriter,r *http.Request){s,e:=Load(a.Dir);if e!=nil{fail(w,e);return};modelDir,e:=ModelDir();if e!=nil{fail(w,e);return};reply(w,map[string]any{"settings":s,"directory":a.Dir,"model_directory":modelDir,"embedded_available":EmbeddedAvailable()})})
 mux.HandleFunc("POST /api/settings",func(w http.ResponseWriter,r *http.Request){var s Settings;if e:=decode(w,r,&s);e!=nil{fail(w,e);return};if e:=Save(a.Dir,s);e!=nil{fail(w,e);return};reply(w,s)})
 mux.HandleFunc("GET /api/models",func(w http.ResponseWriter,r *http.Request){reply(w,Models(a.Dir))})
 mux.HandleFunc("GET /api/download",func(w http.ResponseWriter,r *http.Request){a.mu.Lock();defer a.mu.Unlock();reply(w,a.download)})
 mux.HandleFunc("POST /api/download",func(w http.ResponseWriter,r *http.Request){var req struct{ID string};if e:=decode(w,r,&req);e!=nil{fail(w,e);return};valid:=false;for _,m:=range Models(a.Dir){if m.ID==req.ID{valid=true}};if !valid{fail(w,fmt.Errorf("unknown model"));return}
 a.mu.Lock();if a.cancel!=nil{a.mu.Unlock();fail(w,fmt.Errorf("download already active"));return};ctx,cancel:=context.WithCancel(context.Background());a.cancel=cancel;a.download=DownloadState{ID:req.ID,Status:"downloading"};a.mu.Unlock()
 go func(){defer cancel();e:=Download(ctx,a.Dir,req.ID,func(n,total int64){a.mu.Lock();a.download.Bytes=n;a.download.Total=total;a.mu.Unlock()});a.mu.Lock();defer a.mu.Unlock();a.cancel=nil;a.download.Status="completed";if e!=nil{a.download.Status="failed";a.download.Error=e.Error();if ctx.Err()!=nil{a.download.Status="cancelled"}}}();reply(w,map[string]bool{"ok":true})})
 mux.HandleFunc("POST /api/cancel",func(w http.ResponseWriter,r *http.Request){a.mu.Lock();defer a.mu.Unlock();if a.cancel!=nil{a.cancel()};reply(w,map[string]bool{"ok":true})})
 mux.HandleFunc("POST /api/prompt/stream",a.streamPrompt)
 mux.HandleFunc("POST /api/test/stream",a.streamTest)
 mux.HandleFunc("POST /api/test",func(w http.ResponseWriter,r *http.Request){if !a.testMu.TryLock(){http.Error(w,"Configuration test already running",409);return};defer a.testMu.Unlock();s,e:=Load(a.Dir);if e!=nil{fail(w,e);return};if s.Provider=="rules"{reply(w,map[string]string{"result":"Deterministic rules available"});return};p,e:=Open(r.Context(),a.Dir,s);if e!=nil{fail(w,e);return};defer p.Close();result,e:=p.Generate(r.Context(),"Return JSON: {\"assignments\":[]}");if e!=nil{fail(w,e);return};if !json.Valid([]byte(result)){fail(w,fmt.Errorf("invalid JSON response"));return};reply(w,map[string]string{"result":result})})
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){host,_,e:=net.SplitHostPort(r.Host);if e!=nil{host=r.Host};if host!="localhost"&&host!="127.0.0.1"&&host!="::1"{http.Error(w,"local host only",403);return};if o:=r.Header.Get("Origin");o!=""&&o!="http://"+r.Host{http.Error(w,"origin denied",403);return};if r.Method!="GET"&&(r.Header.Get("X-Studio-Request")!="1"||!(strings.HasPrefix(r.Header.Get("Content-Type"),"application/json")||r.URL.Path=="/api/upload"&&strings.HasPrefix(r.Header.Get("Content-Type"),"multipart/form-data"))){http.Error(w,"request header required",403);return};w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Cache-Control","no-store");mux.ServeHTTP(w,r)})
}
func(a *Admin)Serve(port int,openBrowser ...bool)error{if port<1||port>65535{return fmt.Errorf("invalid port")};if e:=os.MkdirAll(a.Dir,0700);e!=nil{return e};address:=fmt.Sprintf("127.0.0.1:%d",port);l,e:=net.Listen("tcp",address);if e!=nil{return e};fmt.Println("Command Studio Administration: http://"+address);s:=http.Server{Handler:a.Handler(),ReadHeaderTimeout:5*time.Second};defer l.Close();return browser.ServeWindow(&s,l,len(openBrowser)>0&&openBrowser[0],a.cancelDownloadAndWait)}

func(a *Admin)cancelDownloadAndWait(){
 a.mu.Lock();if a.cancel!=nil{a.cancel()};a.mu.Unlock()
 deadline:=time.NewTimer(5*time.Second);defer deadline.Stop()
 tick:=time.NewTicker(50*time.Millisecond);defer tick.Stop()
 for{a.mu.Lock();active:=a.cancel!=nil;a.mu.Unlock();if !active{return};select{case <-deadline.C:return;case <-tick.C:}}
}
