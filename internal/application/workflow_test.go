package application
import "testing"
func TestLayers(t *testing.T){w:=Workflow{ID:"demo",Steps:[]Step{{ID:"a"},{ID:"b",DependsOn:[]string{"a"}},{ID:"c",DependsOn:[]string{"a"}}}};l,e:=Layers(w);if e!=nil||len(l)!=2||len(l[1])!=2{t.Fatalf("%v %v",l,e)};w.Steps[0].DependsOn=[]string{"c"};if _,e=Layers(w);e==nil{t.Fatal("cycle accepted")}}
