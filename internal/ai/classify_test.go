package ai
import("testing";"context";"github.com/r14r/command-studio/internal/config";"github.com/r14r/command-studio/internal/model")
type fakeProvider string
func(f fakeProvider)Generate(context.Context,string)(string,error){return string(f),nil}
func(f fakeProvider)Close()error{return nil}
func TestClassify(t *testing.T){c:=&config.Config{Recipes:map[string]config.Recipe{"build":{}}};rs:=[]model.Recipe{{Name:"build"}};eligible:=map[string]bool{"build":true};as,e:=Classify(context.Background(),fakeProvider(`{"assignments":[{"id":"build","group":"Docker","subgroup":"Build","label":"Build images","icon":"hammer"}]}`),rs,c,eligible);if e!=nil{t.Fatal(e)};Apply(c,as,nil);if *c.Recipes["build"].Group!="Docker / Build"{t.Fatal(c)};if _,e=Classify(context.Background(),fakeProvider(`{"assignments":[{"id":"invented","group":"Docker","label":"Build","icon":"hammer"}]}`),rs,c,eligible);e==nil{t.Fatal("invented ID accepted")}}
