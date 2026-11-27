package resolver

import (
 "errors"
 "context"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)
func TestSelectorTimeout(t *testing.T){
 if runtime.GOOS=="windows"{t.Skip("POSIX shell fixture")}
 dir:=t.TempDir()
 if e:=os.WriteFile(filepath.Join(dir,"just"),[]byte("#!/bin/sh\nsleep 60 &\nwait\n"),0755);e!=nil{t.Fatal(e)}
 t.Setenv("PATH",dir+string(os.PathListSeparator)+os.Getenv("PATH"))
 start:=time.Now()
 _,e:=runSourceWithTimeout(dir,"justfile","options-books",func(string,...any){},func(string,[]byte){},250*time.Millisecond)
 if !errors.Is(e,context.DeadlineExceeded)||!strings.Contains(e.Error(),"250ms"){t.Fatalf("expected deadline error, got %v",e)}
 if time.Since(start)>10*time.Second{t.Fatal("selector child process did not terminate promptly")}
}
