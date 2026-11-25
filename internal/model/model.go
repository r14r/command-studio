package model
import("encoding/json";"fmt";"math";"regexp";"strconv";"strings")
type Parameter struct {
 Name string `json:"name"`
 Kind string `json:"kind"`
 Default json.RawMessage `json:"default"`
 Help string `json:"help"`
 Long string `json:"long"`
 Short string `json:"short"`
 Flag bool `json:"flag"`
 UI UIParam `json:"-"`
 UIOnly bool `json:"-"`
}
func(p Parameter) Optional()bool{return p.UIOnly||p.Flag||p.Kind=="star"||(len(p.Default)>0&&string(p.Default)!="null")}
func(p Parameter) Hint()string{
 s:="Required";if p.Optional(){s="Optional — blank uses Just default"}
 if p.Kind=="plus"||p.Kind=="star"{s+="; space-separated values"}
 if p.Flag{s="true to enable; blank to omit"}
 if p.Help!=""{s=p.Help+" · "+s};if p.UI.Description!=""{s=p.UI.Description+" · "+s};if len(p.UI.Options)>0{s+="; allowed: "+strings.Join(p.UI.Options,", ")};return s
}
type Recipe struct{Name string; Description string; Group string; Params []Parameter; Label string; Confirm bool; Icon string; Hidden bool}
type UIParam struct {
 Label, Description, Type, Default, Min, Max, Source, FlagName string
 HasDefault, Required bool
 Options []string
}
var ValidUIFlag=regexp.MustCompile(`^--[a-z][a-z0-9-]*$`)
func (r Recipe) Title()string{if r.Label!=""{return r.Label};return r.Name}
func (p Parameter) LabelText()string{if p.UI.Label!=""{return p.UI.Label};return p.Name}
func (p Parameter) Initial()string{
 if p.UI.HasDefault{return p.UI.Default}
 if p.Flag||p.UI.Type=="checkbox"{return "false"}
 var v string;if json.Unmarshal(p.Default,&v)==nil&&string(p.Default)!="null"{return v}
 return ""
}
func (p Parameter) Validate(v string)error{
 if v==""{if p.UI.Required{return fmt.Errorf("%s is required",p.Name)};return nil}
 if p.UI.Type=="select"||len(p.UI.Options)>0 {
  valid:=false;for _,o:=range p.UI.Options{if o==v{valid=true}}
  if len(p.UI.Options)>0&&!valid{return fmt.Errorf("%s: choose one of %s",p.Name,strings.Join(p.UI.Options,", "))}
 }
 if p.UI.Type=="checkbox"&&v!="true"&&v!="false"{return fmt.Errorf("%s: enter true or false",p.Name)}
 if p.UI.Type=="number"||p.UI.Min!=""||p.UI.Max!=""{
  n,e:=strconv.ParseFloat(v,64);if e!=nil||math.IsNaN(n)||math.IsInf(n,0){return fmt.Errorf("%s must be a finite number",p.Name)}
  for _,bound:=range []struct{value string;min bool}{{p.UI.Min,true},{p.UI.Max,false}}{
   if bound.value==""{continue};b,e:=strconv.ParseFloat(bound.value,64)
   if e!=nil||math.IsNaN(b)||math.IsInf(b,0){return fmt.Errorf("%s: invalid numeric constraint",p.Name)}
   if bound.min&&n<b||!bound.min&&n>b{return fmt.Errorf("%s must be within configured bounds",p.Name)}
  }
 }
 return nil
}
