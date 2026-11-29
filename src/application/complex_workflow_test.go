package application
import("testing";"path/filepath";"reflect";"github.com/r14r/command-studio/src/model")
func TestComplexWorkflowLayers(t *testing.T){
 c,e:=Load(filepath.Join("..","..","examples"));if e!=nil{t.Fatal(e)}
 names:=[]string{"prepare","research","outline","write","illustrate","edit","check-images","render-pdf","render-epub","render-web","validate","publish","prompts","images","pdf","epub","finish"}
 for _,n:=range names{c.AddRecipes([]model.Recipe{{Name:n}})}
 if e=c.PrepareWorkflows();e!=nil{t.Fatal(e)}
 layers,e:=Layers(c.Workflows["complete-production"]);if e!=nil{t.Fatal(e)}
 var got [][]string;for _,l:=range layers{var ids []string;for _,s:=range l{ids=append(ids,s.ID)};got=append(got,ids)}
 want:=[][]string{{"prepare"},{"research"},{"outline"},{"write","illustrate"},{"edit","check-images"},{"render-pdf","render-epub","render-web"},{"validate"},{"publish"}}
 if !reflect.DeepEqual(got,want){t.Fatalf("layers = %v; want %v",got,want)}
}
