package resolver
import("strings";"github.com/r14r/command-studio/internal/model")
func Group(n string)string{
 switch strings.Split(n,"-")[0]{
 case "build","compile","make":return "Build"
 case "test","ci","check","lint","verify","validate","doctor":return "Development"
 case "clean","remove","delete","uninstall","migrate","repair":return "Maintenance"
 case "install","bootstrap","setup","init":return "Setup"
 case "studio","terminal","run","serve","preview":return "Application"
 case "package","release","deploy","publish","export":return "Publishing"
 case "default","help","list","version","show":return "Information"
 };return "Other"
}
func Type(p model.Parameter)string{
 if p.Flag{return "checkbox"}
 switch strings.ToLower(p.Name){case "root","path","file","directory","dir":return "path"}
 if strings.Contains(strings.ToLower(p.Name),"password"){return "password"}
 return "text"
}
