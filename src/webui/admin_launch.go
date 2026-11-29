package webui
import("fmt";"net/http";"os";"os/exec")
func(s *Server)launchAdmin(w http.ResponseWriter,r *http.Request){
 exe,e:=os.Executable();if e!=nil{fail(w,e,500);return}
 args:=[]string{"admin","--root",s.Root};if s.Justfile!=""{args=append(args,"--justfile",s.Justfile)}
 cmd:=exec.Command(exe,args...);cmd.Dir=s.Root;cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 if e=cmd.Start();e!=nil{fail(w,e,500);return}
 go func(){if e:=cmd.Wait();e!=nil{fmt.Fprintln(os.Stderr,"Admin:",e)}}()
 jsonOut(w,map[string]string{"message":"Administration launch requested"})
}
