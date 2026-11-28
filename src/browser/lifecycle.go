package browser

import (
 "context"
 "errors"
 "fmt"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "runtime"
 "strconv"
 "strings"
 "time"
)

// TrackWindow opens a dedicated window and waits until that window disappears.
// Unsupported browsers/platforms still open normally, but never guess closure
// from a shared browser process or from HTTP inactivity.
func TrackWindow(ctx context.Context,address string)error{
 u,e:=url.Parse(address);if e!=nil||u.Scheme!="http"||u.Hostname()!="127.0.0.1"||u.User!=nil{return fmt.Errorf("expected a local HTTP address")}
 if os.Getenv("SSH_CONNECTION")!=""||os.Getenv("SSH_TTY")!=""{return fmt.Errorf("remote shell: open the printed URL manually")}
 if runtime.GOOS=="darwin"{
  for _,candidate:=range candidates("darwin"){
   if len(candidate)<4||candidate[0]!="osascript"||candidate[2]==safariScript{continue}
   app:=chromiumApp(candidate[2]);if app==""{continue}
   id,err:=script(ctx,trackedOpenScript(app),address)
   if err!=nil{fmt.Fprintln(os.Stderr,"Browser window tracking:",err);continue}
   if n,err:=strconv.ParseInt(id,10,64);err!=nil||n<1{return fmt.Errorf("browser opened but returned no usable window ID; stop manually")}
   fmt.Println("Browser window:",id,"(closing it stops Command Studio)")
   return watchWindow(ctx,func(ctx context.Context)(bool,error){
    state,err:=script(ctx,trackedExistsScript(app),id)
    if err!=nil{return false,err};switch state{case "open":return true,nil;case "closed":return false,nil;default:return false,fmt.Errorf("unexpected browser state %q",state)}
   },time.Second)
  }
 }
 if e=OpenWindow(address);e!=nil{return e}
 return fmt.Errorf("window tracking unavailable for this browser/platform; stop with Ctrl+C")
}
func chromiumApp(s string)string{
 for _,app:=range []string{"Google Chrome","Chromium","Microsoft Edge","Brave Browser"}{if s==macChromiumScript(app){return app}}
 return ""
}
func script(ctx context.Context,source,arg string)(string,error){
 ctx,cancel:=context.WithTimeout(ctx,20*time.Second);defer cancel()
 b,e:=exec.CommandContext(ctx,"osascript","-e",source,"--",arg).CombinedOutput()
 if e!=nil{return "",fmt.Errorf("%w: %s",e,strings.TrimSpace(string(b)))};return strings.TrimSpace(string(b)),nil
}
func trackedOpenScript(app string)string{return `on run argv
 tell application "`+app+`"
  set newWindow to make new window
  set URL of active tab of newWindow to item 1 of argv
  set windowID to id of newWindow
  activate
  return windowID as text
 end tell
end run`}
func trackedExistsScript(app string)string{return `on run argv
 if application "`+app+`" is not running then return "closed"
 tell application "`+app+`"
  set wantedID to (item 1 of argv) as integer
  if exists (window id wantedID) then return "open"
  return "closed"
 end tell
end run`}

// Require two consecutive confirmed closed observations. Transient errors
// must not stop a running workflow.
func watchWindow(ctx context.Context,probe func(context.Context)(bool,error),interval time.Duration)error{
 ticker:=time.NewTicker(interval);defer ticker.Stop();closed,failures:=0,0
 for{select{case <-ctx.Done():return ctx.Err();case <-ticker.C:
  open,e:=probe(ctx);if e!=nil{closed=0;failures++;if failures>=3{return fmt.Errorf("browser tracking lost: %w; stop manually",e)};continue}
  failures=0;if open{closed=0}else{closed++;if closed>=2{return nil}}
 }}
}

// ServeWindow manages the listener and browser lifetime. Headless mode
// deliberately does not install a window watcher.
func ServeWindow(server *http.Server,listener net.Listener,open bool,beforeStop func())error{
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 // Cancel in-flight request contexts as soon as the tracked window closes.
 server.BaseContext=func(net.Listener)context.Context{return ctx}
 if open{go func(){
  e:=TrackWindow(ctx,"http://"+listener.Addr().String())
  if ctx.Err()!=nil{return}
  if e!=nil{fmt.Println("Browser:",e);return}
  fmt.Println("Browser window closed. Stopping Command Studio...")
  cancel()
  if beforeStop!=nil{beforeStop()}
  shutdown,stop:=context.WithTimeout(context.Background(),5*time.Second);defer stop()
  if e:=server.Shutdown(shutdown);e!=nil{_ = server.Close()}
 }()}
 e:=server.Serve(listener)
 if errors.Is(e,http.ErrServerClosed){return nil};return e
}
