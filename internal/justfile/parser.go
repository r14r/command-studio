package justfile
import("encoding/json";"fmt";"sort";"strings";"github.com/r14r/command-studio/internal/model")
type rawRecipe struct{
 Doc string `json:"doc"`
 Private bool `json:"private"`
 Attributes []json.RawMessage `json:"attributes"`
 Parameters []model.Parameter `json:"parameters"`
}
type rawAlias struct{Target string `json:"target"`;Attributes []json.RawMessage `json:"attributes"`}
type rawFile struct{
 Recipes map[string]rawRecipe `json:"recipes"`
 Modules map[string]rawFile `json:"modules"`
 Aliases map[string]rawAlias `json:"aliases"`
}
func attributes(a []json.RawMessage)(groups []string,private bool){
 for _,v:=range a{
  var s string;if json.Unmarshal(v,&s)==nil{if s=="private"{private=true};continue}
  var m map[string]json.RawMessage;if json.Unmarshal(v,&m)!=nil{continue}
  if _,ok:=m["private"];ok{private=true}
  if g,ok:=m["group"];ok{var name string;if json.Unmarshal(g,&name)==nil&&name!=""{groups=append(groups,name)}}
 };return
}
func DecodeRecipes(data []byte)([]model.Recipe,error){
 var file rawFile;if err:=json.Unmarshal(data,&file);err!=nil{return nil,err}
 if file.Recipes==nil{return nil,fmt.Errorf("unsupported Just JSON dump: missing recipes")}
 var result []model.Recipe
 var walk func(rawFile,string)
 walk=func(f rawFile,prefix string){
  add:=func(name string,r rawRecipe,attrs []json.RawMessage,desc string){
   gs,priv:=attributes(attrs);provider:=strings.HasPrefix(name,"options-");if (priv||r.Private||strings.HasPrefix(name,"_"))&&!provider{return}
   if len(gs)==0{gs=[]string{"Ungrouped"}}
   for _,g:=range gs{if prefix!=""{g=strings.TrimSuffix(prefix,"::")+" / "+g};result=append(result,model.Recipe{Name:prefix+name,Description:desc,Group:g,Params:r.Parameters,Hidden:provider&&(priv||r.Private)})}
  }
  for name,r:=range f.Recipes{if !r.Private||strings.HasPrefix(name,"options-"){add(name,r,r.Attributes,r.Doc)}}
  for name,a:=range f.Aliases{if r,ok:=f.Recipes[a.Target];ok{attrs:=a.Attributes;if gs,_:=attributes(attrs);len(gs)==0{attrs=append(append([]json.RawMessage{},attrs...),r.Attributes...)};add(name,r,attrs,"Alias for "+a.Target+" — "+r.Doc)}}
  for name,m:=range f.Modules{if !strings.HasPrefix(name,"_"){walk(m,prefix+name+"::")}}
 };walk(file,"")
 sort.Slice(result,func(i,j int)bool{if result[i].Group==result[j].Group{return result[i].Name<result[j].Name};return result[i].Group<result[j].Group})
 return result,nil
}
