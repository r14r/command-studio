package executor
import("context";"os/exec";"time")
func Process(ctx context.Context,root,name string,args ...string)*exec.Cmd{
 cmd:=exec.CommandContext(ctx,name,args...)
 cmd.Dir=root
 cmd.WaitDelay=2*time.Second
 configureCancellation(cmd)
 return cmd
}
func Command(ctx context.Context,root,file string,args ...string)*exec.Cmd{
 return Process(ctx,root,"just",append([]string{"--justfile",file,"--working-directory",root,"--"},args...)...)
}
