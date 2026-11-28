package browser

import (
 "fmt"
 "context"
 "time"
 "os"
 "os/exec"
 "runtime"
 "strings"
 "net/url"
)

// OpenWindow deliberately avoids generic URL openers, which may reuse a tab.
func OpenWindow(address string) error {
 u,e:=url.Parse(address)
 if e!=nil||u.Scheme!="http"||u.Hostname()!="127.0.0.1" {return fmt.Errorf("expected a local HTTP address")}
 if os.Getenv("SSH_CONNECTION")!=""||os.Getenv("SSH_TTY")!="" {return fmt.Errorf("remote shell: open the printed URL manually")}
 if runtime.GOOS=="linux"&&os.Getenv("DISPLAY")==""&&os.Getenv("WAYLAND_DISPLAY")==""{return fmt.Errorf("no graphical session")}
 for _,candidate:=range candidates(runtime.GOOS){
  if len(candidate)==0{continue}
  path,e:=exec.LookPath(candidate[0]);if e!=nil{continue}
  args:=append(append([]string(nil),candidate[1:]...),address)
  cmd:=exec.Command(path,args...)
  if candidate[0]=="osascript"{ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);out,err:=exec.CommandContext(ctx,path,args...).CombinedOutput();cancel();if err==nil{return nil};fmt.Fprintf(os.Stderr,"Browser automation: %v %s\n",err,out);continue}
  if e=cmd.Start();e==nil{done:=make(chan error,1);go func(){done<-cmd.Wait()}();select{case err:=<-done:if err==nil{return nil};fmt.Fprintln(os.Stderr,"Browser launch:",err);case <-time.After(800*time.Millisecond):return nil}}
 }
 return fmt.Errorf("no supported browser found; open the printed URL manually")
}
func candidates(platform string)[][]string{
 switch platform{
 case "darwin":
  out:=[][]string{}
  for _,app:=range []string{"Google Chrome","Chromium","Microsoft Edge","Brave Browser","Firefox"}{
   if _,e:=os.Stat("/Applications/"+app+".app");e!=nil{home,_:=os.UserHomeDir();if _,e=os.Stat(home+"/Applications/"+app+".app");e!=nil{continue}}
   flag:="--new-window";if app=="Firefox"{flag="-new-window"}
   root:="/Applications/";if _,e:=os.Stat(root+app+".app");e!=nil{home,_:=os.UserHomeDir();root=home+"/Applications/"};binary:=app;if app=="Firefox"{binary="firefox"};if app!="Firefox"{out=append(out,[]string{"osascript","-e",macChromiumScript(app),"--"})};out=append(out,[]string{root+app+".app/Contents/MacOS/"+binary,flag})
  }
  // Safari supports explicit new windows via AppleScript; do not use open URL.
  out=append(out,[]string{"osascript","-e",safariScript,"--"})
  return out
 case "linux":return [][]string{{"google-chrome","--new-window"},{"chromium","--new-window"},{"chromium-browser","--new-window"},{"microsoft-edge","--new-window"},{"brave-browser","--new-window"},{"firefox","-new-window"}}
 case "windows":
  out:=[][]string{}
  for _,root:=range []string{os.Getenv("ProgramFiles"),os.Getenv("ProgramFiles(x86)"),os.Getenv("LOCALAPPDATA")}{
   if strings.TrimSpace(root)==""{continue}
   out=append(out,[]string{root+`\Google\Chrome\Application\chrome.exe`,"--new-window"},[]string{root+`\Microsoft\Edge\Application\msedge.exe`,"--new-window"},[]string{root+`\Mozilla Firefox\firefox.exe`,"-new-window"})
  }
  return out
 }
 return nil
}
const safariScript = `on run argv
 tell application "Safari"
  make new document with properties {URL:item 1 of argv}
  activate
 end tell
end run`

func macChromiumScript(app string)string{return `on run argv
 tell application "`+app+`"
  set newWindow to make new window
  set URL of active tab of newWindow to item 1 of argv
  activate
 end tell
end run`}
