package main

import (
 "fmt"
 "os"
 "os/exec"
 "strings"
 "sync"
 "time"
)

var debugEnabled bool
var debugMu sync.Mutex

// debugLog is silent unless --debug is set, and writes diagnostics to stderr.
// Do not log recipe arguments or arbitrary environment variables: they may contain secrets.
func debugLog(format string, args ...any) {
 if !debugEnabled {return}
 debugMu.Lock()
 defer debugMu.Unlock()
 fmt.Fprintf(os.Stderr,"[DEBUG %s] %s\n",time.Now().Format("15:04:05.000"),fmt.Sprintf(format,args...))
}

func debugOutput(label string, b []byte) {
 if !debugEnabled{return}
 const limit=4096
 s:=string(b)
 if len(s)>limit{s=s[:limit]+"... [truncated]"}
 if s==""{debugLog("%s: <empty>",label);return}
 debugLog("%s (%d bytes): %q",label,len(b),strings.TrimSpace(s))
}

func debugStartup(){
 if !debugEnabled{return}
 if executable,err:=os.Executable();err==nil{debugLog("studio executable=%q version=%q",executable,versionString())}else{debugLog("studio executable lookup failed: %v",err)}
 if justPath,err:=exec.LookPath("just");err==nil{debugLog("just executable=%q",justPath)}else{debugLog("just lookup failed: %v",err)}
}
