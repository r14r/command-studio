package webui
import("context";"crypto/rand";"encoding/hex";"encoding/json";"fmt";"io";"net";"net/http";"path/filepath";"strings";"sync";"time";"github.com/r14r/command-studio/src/browser";"github.com/r14r/command-studio/src/application";"github.com/r14r/command-studio/src/model";"github.com/r14r/command-studio/src/resolver")
type Server struct{Root,Justfile string; Catalog *application.Catalog; Recipes []model.Recipe; mu sync.Mutex; busy bool; manager RunManager; providers application.ProviderEngine}
func jsonOut(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,e error,status int){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);jsonOut(w,map[string]string{"error":e.Error()})}
func(s *Server)resolve(cmd application.Command)(application.Command,error){
 if cmd.Recipe==nil{return cmd,nil};r,e:=resolver.Resolve(*cmd.Recipe,s.Root,s.Justfile,s.Recipes,nil,nil);if e!=nil{return cmd,e};cmd.Recipe=&r
 cmd.Parameters=append([]application.Parameter(nil),cmd.Parameters...)
 for i:=range cmd.Parameters{cmd.Parameters[i].Options=r.Params[i].UI.Options};return cmd,nil
}
func(s *Server)resolveValues(ctx context.Context,cmd application.Command,values map[string]string)(application.Command,error){cmd,e:=s.resolve(cmd);if e!=nil{return cmd,e};cmd.Parameters,e=s.providers.Resolve(ctx,cmd.Parameters,values);return cmd,e}
func(s *Server)Handler(static string)http.Handler{
 s.manager.init(s.Root);s.providers.Root=s.Root;s.providers.Justfile=s.Justfile;s.providers.Catalog=s.Catalog
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /api/project",func(w http.ResponseWriter,r *http.Request){title:=strings.TrimSpace(s.Catalog.Studio.Title);if title==""{title=filepath.Base(filepath.Clean(s.Root))};jsonOut(w,map[string]string{"title":title})})
 mux.HandleFunc("GET /api/commands",func(w http.ResponseWriter,r *http.Request){jsonOut(w,s.Catalog.List())})
 mux.HandleFunc("GET /api/command",func(w http.ResponseWriter,r *http.Request){cmd,ok:=s.Catalog.Commands[r.URL.Query().Get("id")];if !ok{http.NotFound(w,r);return};cmd,e:=s.resolve(cmd);if e!=nil{fail(w,e,400);return};jsonOut(w,cmd)})
 mux.HandleFunc("GET /api/workflows",func(w http.ResponseWriter,r *http.Request){jsonOut(w,s.workflowList())})
 mux.HandleFunc("POST /api/parameters",func(w http.ResponseWriter,r *http.Request){var req runRequest;if e:=decode(w,r,&req);e!=nil{fail(w,e,400);return};if req.Workflow{v,ok:=s.Catalog.Workflows[req.ID];if !ok{http.NotFound(w,r);return};ps,e:=s.providers.Resolve(r.Context(),v.Parameters,req.Values);if e!=nil{fail(w,e,400);return};jsonOut(w,ps);return};v,ok:=s.Catalog.Commands[req.ID];if !ok{http.NotFound(w,r);return};v,e:=s.resolveValues(r.Context(),v,req.Values);if e!=nil{fail(w,e,400);return};jsonOut(w,v.Parameters)})
 mux.HandleFunc("POST /api/admin",s.launchAdmin)
 mux.HandleFunc("POST /api/upload",s.upload)
 mux.HandleFunc("POST /api/run",func(w http.ResponseWriter,r *http.Request){var req runRequest;if e:=decode(w,r,&req);e!=nil{fail(w,e,400);return};if req.Values==nil{req.Values=map[string]string{}};id,e:=s.start(req.ID,req.Workflow,req.Values,req.Confirmed,req.Resume);if e!=nil{fail(w,e,400);return};jsonOut(w,map[string]string{"id":id})})
 mux.HandleFunc("GET /api/events",s.events)
 mux.HandleFunc("GET /api/runs",func(w http.ResponseWriter,r *http.Request){jsonOut(w,s.manager.list())})
 mux.HandleFunc("GET /api/run",func(w http.ResponseWriter,r *http.Request){v,ok:=s.manager.get(r.URL.Query().Get("id"));if !ok{http.NotFound(w,r);return};jsonOut(w,v)})
 mux.HandleFunc("POST /api/cancel",func(w http.ResponseWriter,r *http.Request){var req runRequest;if e:=decode(w,r,&req);e!=nil{fail(w,e,400);return};if !s.manager.stop(req.ID){http.NotFound(w,r);return};jsonOut(w,map[string]bool{"ok":true})})
 mux.HandleFunc("GET /api/files",func(w http.ResponseWriter,r *http.Request){v,e:=s.files(r.URL.Query().Get("path"));if e!=nil{fail(w,e,400);return};jsonOut(w,v)})
 mux.HandleFunc("GET /api/file",func(w http.ResponseWriter,r *http.Request){v,e:=s.readFile(r.URL.Query().Get("path"));if e!=nil{fail(w,e,400);return};jsonOut(w,map[string]string{"content":v,"revision":revision(v)})})
 mux.HandleFunc("POST /api/file",func(w http.ResponseWriter,r *http.Request){var req struct{Path string;Revision string;Content string};if e:=decode(w,r,&req);e!=nil{fail(w,e,400);return};if e:=s.saveFile(req.Path,req.Revision,req.Content);e!=nil{fail(w,e,409);return};jsonOut(w,map[string]string{"revision":revision(req.Content)})})
 mux.Handle("/",frontendHandler(static))
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  host,_,e:=net.SplitHostPort(r.Host);if e!=nil{host=r.Host};if host!="localhost"&&host!="127.0.0.1"&&host!="[::1]"&&host!="::1"{http.Error(w,"local host only",403);return}
  if (r.Method!="GET"&&r.Method!="HEAD"||r.URL.Path=="/api/command"||r.URL.Path=="/api/file"||r.URL.Path=="/api/files")&&r.Header.Get("X-Studio-Request")!="1"&&r.Header.Get("X-Wizard-Request")!="1"{http.Error(w,"request header required",403);return}
  if origin:=r.Header.Get("Origin");origin!=""&&origin!="http://"+r.Host{http.Error(w,"origin denied",403);return}
  w.Header().Set("X-Content-Type-Options","nosniff");mux.ServeHTTP(w,r)
 })
}
type limitBuffer struct{mu sync.Mutex;b strings.Builder;limit int;truncated bool;notify func();live io.Writer}
func(b *limitBuffer)Write(p []byte)(int,error){b.mu.Lock();n:=len(p);if b.live!=nil{_,_=b.live.Write(p)};left:=b.limit-b.b.Len();changed:=left>0&&n>0||!b.truncated&&left<n;if left<n{b.truncated=true;if left<0{left=0};p=p[:left]};b.b.Write(p);b.mu.Unlock();if changed&&b.notify!=nil{b.notify()};return n,nil}
func(b *limitBuffer)String()string{b.mu.Lock();defer b.mu.Unlock();s:=b.b.String();if b.truncated{s+="\n[output truncated]"};return s}
var _ io.Writer=(*limitBuffer)(nil)
func(s *Server)Serve(port int,static string,openBrowser ...bool)error{
 if port<1||port>65535{return fmt.Errorf("invalid port")};if e:=validateFrontend(static);e!=nil{return e}
 address:=fmt.Sprintf("127.0.0.1:%d",port);fmt.Println("Command Studio: http://"+address)
 handler:=s.Handler(static);if s.manager.initErr!=nil{return s.manager.initErr};defer s.manager.db.Close();server:=&http.Server{Addr:address,Handler:handler,ReadHeaderTimeout:5*time.Second};listener,e:=net.Listen("tcp",address);if e!=nil{return e};defer listener.Close();return browser.ServeWindow(server,listener,len(openBrowser)>0&&openBrowser[0],s.manager.cancelAndWait)
}
// reserved for future execution IDs
func NewID()string{b:=make([]byte,16);if _,e:=rand.Read(b);e!=nil{return ""};return hex.EncodeToString(b)}

type runRequest struct{ID string `json:"id"`;Values map[string]string `json:"values"`;Confirmed bool `json:"confirmed"`;Workflow bool `json:"workflow"`;Resume string `json:"resume"`}
func decode(w http.ResponseWriter,r *http.Request,v any)error{if !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){return fmt.Errorf("JSON required")};d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,2*1024*1024));d.DisallowUnknownFields();return d.Decode(v)}
