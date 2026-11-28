package ai

import (
 "strings"
 "testing"
 "github.com/r14r/command-studio/src/application"
 "github.com/r14r/command-studio/src/model"
)
func TestAppendWorkflow(t *testing.T){
 data:=[]byte("# keep this comment\nversion: 3\nstudio:\n  title: Example\nrecipes:\n  build:\n    label: Build\n")
 catalog,e:=application.Decode(data);if e!=nil{t.Fatal(e)}
 catalog.Commands=map[string]application.Command{}
 rs:=[]model.Recipe{{Name:"build",Params:[]model.Parameter{{Name:"book"}}},{Name:"options-books",Hidden:true}}
 catalog.AddRecipes(rs)
 req:=workflowRequest{ID:"production",Label:"Production",Parameters:[]workflowParam{{Name:"book",Type:"select",Source:"options-books"}},Steps:[]workflowStep{{ID:"build",Command:"just:build",Values:map[string]string{"book":"${params.book}"}}}}
 out,e:=appendWorkflow(data,catalog,rs,req);if e!=nil{t.Fatal(e)}
 if !strings.Contains(string(out),"# keep this comment"){t.Fatal("comment lost")}
 got,e:=application.Decode(out);if e!=nil{t.Fatal(e)}
 if got.Studio.Title!="Example"||got.Recipes["build"].Label==nil||got.Providers["workflow-production-book"].Args[0]!="options-books"||got.Workflows["production"].Steps[0].Values["book"]!="${params.book}"{t.Fatalf("incorrect saved catalog: %s",out)}
}
func TestAppendWorkflowRejectsCycle(t *testing.T){
 c:=&application.Catalog{Commands:map[string]application.Command{"just:build":{}}}
 _,e:=appendWorkflow([]byte("version: 3\n"),c,nil,workflowRequest{ID:"cycle",Label:"Cycle",Parallel:true,Steps:[]workflowStep{{ID:"a",Command:"just:build",DependsOn:[]string{"b"}},{ID:"b",Command:"just:build",DependsOn:[]string{"a"}}}})
 if e==nil{t.Fatal("cycle accepted")}
}
