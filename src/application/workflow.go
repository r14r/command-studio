package application
import("fmt";"sort")
type Step struct{ID string `yaml:"id" json:"id"`;Label string `yaml:"label" json:"label"`;Command string `yaml:"command" json:"command"`;DependsOn []string `yaml:"depends_on" json:"depends_on"`;Retry int `yaml:"retry" json:"retry"`;When string `yaml:"when" json:"when"`;Values map[string]string `yaml:"values" json:"-"`}
type Workflow struct{ID string `yaml:"-" json:"id"`;Label string `yaml:"label" json:"label"`;Description string `yaml:"description" json:"description"`;Group string `yaml:"group" json:"group"`;Parameters []Parameter `yaml:"parameters" json:"parameters"`;Steps []Step `yaml:"steps" json:"steps"`;Parallel bool `yaml:"parallel" json:"parallel"`}
func(c *Catalog)PrepareWorkflows()error{
 for id,w:=range c.Workflows{w.ID=id;if w.Label==""{w.Label=id};var e error;w.Parameters,e=c.Expand(w.Parameters);if e!=nil{return e};if e=c.validateParameters(w.Parameters);e!=nil{return e};seen:=map[string]bool{};for i,s:=range w.Steps{if s.ID==""||seen[s.ID]{return fmt.Errorf("workflow %s: duplicate or empty step",id)};seen[s.ID]=true;if _,ok:=c.Commands[s.Command];!ok{return fmt.Errorf("workflow %s: unknown command %s",id,s.Command)};if s.Retry<0||s.Retry>5{return fmt.Errorf("invalid retry")};if !w.Parallel&&i>0&&len(s.DependsOn)==0{s.DependsOn=[]string{w.Steps[i-1].ID}};w.Steps[i]=s};if len(w.Steps)==0{return fmt.Errorf("empty workflow %s",id)};if _,e=Layers(w);e!=nil{return e};c.Workflows[id]=w};return nil
}
func Layers(w Workflow)([][]Step,error){
 remaining:=map[string]Step{};done:=map[string]bool{};for _,s:=range w.Steps{remaining[s.ID]=s};var layers [][]Step
 for len(remaining)>0{var layer []Step;for _,s:=range w.Steps{if _,ok:=remaining[s.ID];!ok{continue};ready:=true;for _,d:=range s.DependsOn{if !done[d]{ready=false}};if ready{layer=append(layer,s)}};if len(layer)==0{return nil,fmt.Errorf("workflow %s: cycle or unknown dependency",w.ID)};for _,s:=range layer{delete(remaining,s.ID);done[s.ID]=true};layers=append(layers,layer)};return layers,nil
}
func(c *Catalog)WorkflowList()[]Workflow{out:=[]Workflow{};for _,w:=range c.Workflows{out=append(out,w)};sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID});return out}
