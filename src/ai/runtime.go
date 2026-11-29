package ai
import("context";"fmt";"strings";"sync";"net";"net/http";"os";"os/exec";"path/filepath";"strconv";"time";"crypto/rand";"encoding/hex";"github.com/r14r/command-studio/src/executor")
func startManaged(ctx context.Context,dir string,s Settings)(Provider,error){
 runtime:=s.Runtime;if !filepath.IsAbs(runtime){if local:=filepath.Join(dir,"runtimes",runtime);filepath.Base(runtime)==runtime{if info,e:=os.Stat(local);e==nil&&info.Mode().IsRegular(){runtime=local}}}
 bin,e:=exec.LookPath(runtime);if e!=nil{return nil,fmt.Errorf("llama-server not installed: %w",e)}
 model,e:=ModelPath(dir,s.Model);if e!=nil{return nil,e};if info,e:=os.Stat(model);e!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("download model first: %s",model)}
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return nil,e};port:=strconv.Itoa(l.Addr().(*net.TCPAddr).Port);l.Close()
 var secret [24]byte;if _,e=rand.Read(secret[:]);e!=nil{return nil,e};key:=hex.EncodeToString(secret[:]);child,cancel:=context.WithCancel(ctx);cmd:=executor.Process(child,dir,bin,"--model",model,"--host","127.0.0.1","--port",port,"--ctx-size",strconv.Itoa(s.ContextSize),"--threads",strconv.Itoa(s.Threads),"--n-gpu-layers","0","--device","none","--alias",s.Model,"--api-key",key)
 logs:=&runtimeLog{secret:key};cmd.Stdout=logs;cmd.Stderr=logs
 if e=cmd.Start();e!=nil{cancel();return nil,e};done:=make(chan error,1);go func(){done<-cmd.Wait();close(done)}()
 stop:=func()error{cancel();<-done;return nil}
 endpoint:="http://127.0.0.1:"+port;deadline:=time.NewTimer(time.Duration(s.Timeout)*time.Second);defer deadline.Stop();ticker:=time.NewTicker(300*time.Millisecond);defer ticker.Stop()
 for{select{case e:=<-done:cancel();return nil,fmt.Errorf("llama-server exited: %v\nExecutable: %s\nModel: %s\nRuntime output:\n%s",e,bin,model,logs.String());case <-ctx.Done():stop();return nil,ctx.Err();case <-deadline.C:stop();return nil,fmt.Errorf("llama-server readiness timeout\nExecutable: %s\nRuntime output:\n%s",bin,logs.String());case <-ticker.C:
 probe,c:=context.WithTimeout(ctx,time.Second);req,_:=http.NewRequestWithContext(probe,"GET",endpoint+"/health",nil);req.Header.Set("Authorization","Bearer "+key);r,e:=localClient().Do(req);ready:=false;if e==nil{ready=r.StatusCode==200;r.Body.Close()};c();if ready{return &HTTPProvider{settings:s,endpoint:endpoint+"/v1",key:key,close:stop},nil}
 }}
}

type runtimeLog struct{mu sync.Mutex;data []byte;secret string}
func(l *runtimeLog)Write(p []byte)(int,error){l.mu.Lock();defer l.mu.Unlock();l.data=append(l.data,p...);if len(l.data)>32768{l.data=append([]byte(nil),l.data[len(l.data)-32768:]...)};return len(p),nil}
func(l *runtimeLog)String()string{l.mu.Lock();defer l.mu.Unlock();s:=string(l.data);if l.secret!=""{s=strings.ReplaceAll(s,l.secret,"[redacted]")};if strings.TrimSpace(s)==""{return "(no output; check macOS DiagnosticReports and runtime compatibility)"};return s}
