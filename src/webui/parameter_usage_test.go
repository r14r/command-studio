package webui
import("testing";"reflect";"github.com/r14r/command-studio/src/application")
func TestWorkflowUsage(t *testing.T){
 s:=Server{Catalog:&application.Catalog{Commands:map[string]application.Command{"a":{Parameters:[]application.Parameter{{Name:"book"}}},"b":{Parameters:[]application.Parameter{{Name:"book"},{Name:"title"}}}},Workflows:map[string]application.Workflow{"w":{Parameters:[]application.Parameter{{Name:"book"},{Name:"name"},{Name:"enabled"}},Steps:[]application.Step{{ID:"first",Command:"a"},{ID:"second",Command:"b",Values:map[string]string{"book":"fixed","title":"${params.name}"},When:"${params.enabled}"}}}}}}
 got:=s.workflowList()[0].ParameterUsage
 want:=map[string][]string{"book":{"first"},"name":{"second"},"enabled":{"second"}}
 if !reflect.DeepEqual(got,want){t.Fatal(got,want)}
}
