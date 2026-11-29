package webui
import("github.com/r14r/command-studio/src/application")
type workflowUsage struct{application.Workflow;ParameterUsage map[string][]string `json:"parameter_usage"`}
func(s *Server)workflowList()[]workflowUsage{
 out:=[]workflowUsage{}
 for _,w:=range s.Catalog.WorkflowList(){
  usage:=map[string][]string{}
  for _,p:=range w.Parameters{
   placeholder:="${params."+p.Name+"}"
   for _,st:=range w.Steps{
    used:=st.When==placeholder
    for _,v:=range st.Values{if v==placeholder{used=true}}
    for _,cp:=range s.Catalog.Commands[st.Command].Parameters{if cp.Name==p.Name{if _,overridden:=st.Values[cp.Name];!overridden{used=true}}}
    if used{usage[p.Name]=append(usage[p.Name],st.ID)}
   }
  }
  out=append(out,workflowUsage{w,usage})
 };return out
}
