//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly
package executor
import("context";"testing";"time";"os/exec";"bytes")
func TestCancelProcessTree(t *testing.T){
 if _,e:=exec.LookPath("sh");e!=nil{t.Skip("shell unavailable")}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 cmd:=Process(ctx,t.TempDir(),"sh","-c","sleep 30 & wait")
 var output bytes.Buffer;cmd.Stdout=&output;cmd.Stderr=&output
 if e:=cmd.Start();e!=nil{t.Fatal(e)}
 done:=make(chan error,1);go func(){done<-cmd.Wait()}()
 time.Sleep(100*time.Millisecond);cancel()
 select{case e:=<-done:if e==nil{t.Fatal("expected cancelled command")};case <-time.After(5*time.Second):t.Fatal("process tree did not terminate")}
}
