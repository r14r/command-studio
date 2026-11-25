package application
import("testing";"reflect")
func TestArguments(t *testing.T){
 c:=Catalog{Applications:map[string]Application{"cli":{Executable:[]string{"python","-m","demo"}}}}
 cmd:=Command{Application:"cli",Args:[]string{"run","${params.book}"},Parameters:[]Parameter{{Name:"book",Required:true}}}
 got,e:=c.Arguments(cmd,map[string]string{"book":"a b; echo no"});if e!=nil||!reflect.DeepEqual(got,[]string{"python","-m","demo","run","a b; echo no"}){t.Fatalf("%v %v",got,e)}
}
