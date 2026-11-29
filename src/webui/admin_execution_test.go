package webui
import("encoding/json";"context";"testing";"runtime";"github.com/r14r/command-studio/src/application")
func TestAdminExecutionSnapshots(t *testing.T){
 if runtime.GOOS=="windows"{t.Skip("POSIX fixture")}
 c:=&application.Catalog{Applications:map[string]application.Application{"shell":{Executable:[]string{"/bin/sh"}}},Commands:map[string]application.Command{"hello":{ID:"hello",Application:"shell",Args:[]string{"-c","printf hello"}}},Workflows:map[string]application.Workflow{"w":{Steps:[]application.Step{{ID:"first",Command:"hello"},{ID:"second",Command:"hello"}}}}}
 if e:=c.PrepareWorkflows();e!=nil{t.Fatal(e)}
 s:=Server{Root:t.TempDir(),Catalog:c};var snapshots []Run
 if e:=s.RunWorkflowSnapshots(context.Background(),"w",nil,func(r Run)error{snapshots=append(snapshots,r);return nil});e!=nil{t.Fatal(e)}
 if len(snapshots)==0{t.Fatal("missing snapshots")};last:=snapshots[len(snapshots)-1];if last.Status!="success"||last.Output==""||len(last.Steps)!=2{t.Fatal(last)}
 for _,st:=range last.Steps{if st.Status!="success"{t.Fatal(st)}}
}

func TestAdminWorkflowParametersEmpty(t *testing.T){
 s:=Server{Root:t.TempDir(),Catalog:&application.Catalog{Workflows:map[string]application.Workflow{"empty":{ID:"empty"}}}}
 params,e:=s.WorkflowParameters(context.Background(),"empty",nil);if e!=nil{t.Fatal(e)}
 data,e:=json.Marshal(params);if e!=nil||string(data)!="[]"{t.Fatalf("expected empty array, got %s (%v)",data,e)}
}
