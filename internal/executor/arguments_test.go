package executor
import("testing";"github.com/r14r/command-studio/internal/model")
func TestArgumentsVirtualFlag(t *testing.T){
 r:=model.Recipe{Name:"generate",Params:[]model.Parameter{{Name:"book"},{Name:"options",Kind:"star"},{Name:"engine",UIOnly:true,UI:model.UIParam{FlagName:"--engine"}}}}
 a,e:=Arguments(r,[]string{"26","","local"});if e!=nil||len(a)!=3||a[2]!="--engine=local"{t.Fatalf("%v %v",a,e)}
}
