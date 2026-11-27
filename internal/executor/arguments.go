package executor
import("fmt";"strings";"github.com/r14r/command-studio/internal/model")
func Arguments(r model.Recipe,values []string)([]string,error){
 if len(values)!=len(r.Params){return nil,fmt.Errorf("parameter count mismatch")}
 args:=[]string{r.Name};omitted:=false
 for i,p:=range r.Params{
  v:=values[i];if v==""&&p.UI.HasDefault{v=p.UI.Default};if err:=p.Validate(v);err!=nil{return nil,err};option:="";if p.Long!=""{option="--"+p.Long}else if p.Short!=""{option="-"+p.Short}
  if p.UIOnly {
   if v!=""{
    if !model.ValidUIFlag.MatchString(p.UI.FlagName){return nil,fmt.Errorf("%s: invalid CLI flag",p.Name)}
    args=append(args,p.UI.FlagName+"="+v)
   }
   continue
  }
  if p.Flag{if v=="true"&&option!=""{args=append(args,option)}else if v!=""&&v!="false"{return nil,fmt.Errorf("%s: enter true or false",p.Name)};continue}
  if v==""{if !p.Optional(){return nil,fmt.Errorf("%s is required",p.Name)};if option==""{omitted=true};continue}
  if option!=""{args=append(args,option,v);continue}
  if omitted{return nil,fmt.Errorf("Supply earlier optional positional parameters before %s",p.Name)}
  if p.Kind=="plus"||p.Kind=="star"{args=append(args,strings.Fields(v)...)}else{args=append(args,v)}
 };return args,nil
}
func Preview(args []string)string{q:=[]string{"just"};for _,a:=range args{if strings.ContainsAny(a," \t\n'\"")||a==""{a="'"+strings.ReplaceAll(a,"'","'\\''")+"'"};q=append(q,a)};return "$ "+strings.Join(q," ")}
func Risk(name string)string{for _,term:=range []string{"delete","remove","clean","reset","deploy","publish","release","push","uninstall","regenerate","rewrite","migrate"}{if strings.Contains(strings.ToLower(name),term){return "This recipe may modify files or external systems. Review before running."}};return ""}

