package webui
import("context";"fmt";"time";"github.com/r14r/command-studio/src/application")
func(s *Server)RunWorkflowSnapshots(ctx context.Context,id string,values map[string]string,emit func(Run)error)error{
 s.manager.init(s.Root);if s.manager.initErr!=nil{return s.manager.initErr};defer s.manager.db.Close()
 s.providers.Root=s.Root;s.providers.Justfile=s.Justfile;s.providers.Catalog=s.Catalog
 run,e:=s.startContext(ctx,id,true,values,true,"",nil);if e!=nil{return e}
 tick:=time.NewTicker(150*time.Millisecond);defer tick.Stop()
 for{snapshot,ok:=s.manager.get(run);if !ok{return fmt.Errorf("run disappeared")};if e=emit(snapshot);e!=nil{s.manager.stop(run);s.manager.cancelAndWait();return e};if snapshot.Status!="running"{return nil};select{case <-ctx.Done():s.manager.stop(run);s.manager.cancelAndWait();return ctx.Err();case <-tick.C:}}
}
func(s *Server)WorkflowParameters(ctx context.Context,id string,values map[string]string)([]application.Parameter,error){
 w,ok:=s.Catalog.Workflows[id];if !ok{return nil,fmt.Errorf("unknown workflow")};p:=application.ProviderEngine{Root:s.Root,Justfile:s.Justfile,Catalog:s.Catalog};params,e:=p.Resolve(ctx,w.Parameters,values);if e!=nil{return nil,e};if params==nil{params=[]application.Parameter{}};return params,nil
}
func(s *Server)WorkflowTarget(id string)(any,error){for _,w:=range s.workflowList(){if w.ID==id{return w,nil}};return nil,fmt.Errorf("unknown workflow")}
