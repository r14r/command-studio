package executor
import("context";"os/exec")
func Command(ctx context.Context,root,file string,args ...string)*exec.Cmd{
 cmd:=exec.CommandContext(ctx,"just",append([]string{"--justfile",file,"--working-directory",root,"--"},args...)...)
 cmd.Dir=root
 return cmd
}
