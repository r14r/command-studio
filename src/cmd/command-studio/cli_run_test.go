package main
import("bytes";"strings";"testing";"github.com/r14r/command-studio/src/application")
func TestCLITargets(t *testing.T){c:=&application.Catalog{Commands:map[string]application.Command{"just:build":{ID:"just:build",Description:"Build app"}},Workflows:map[string]application.Workflow{"release":{ID:"release",Label:"Release"}}};var b bytes.Buffer;if e:=printTargets(&b,c,"");e!=nil{t.Fatal(e)};if !strings.Contains(b.String(),"just:build")||!strings.Contains(b.String(),"workflow:release"){t.Fatal(b.String())};for _,q:=range []string{"1","build","just:build"}{v,e:=resolveTarget(c,q);if e!=nil||v.id!="just:build"||v.workflow{t.Fatal(q,v,e)}};v,e:=resolveTarget(c,"2");if e!=nil||!v.workflow||v.id!="release"{t.Fatal(v,e)};if _,e=resolveTarget(c,"99");e==nil{t.Fatal("invalid number accepted")}}
func TestCLIParameters(t *testing.T){var v cliValues;if e:=v.Set("name=a=b");e!=nil||v["name"]!="a=b"{t.Fatal(v,e)};if v.Set("name=x")==nil||v.Set("broken")==nil{t.Fatal("invalid argument accepted")}}

func TestCLIListFilter(t *testing.T){
 c:=&application.Catalog{Commands:map[string]application.Command{"just:build":{ID:"just:build",Label:"Build"}},Workflows:map[string]application.Workflow{"release":{ID:"release",Label:"Release"}}}
 for _,tc:=range []struct{filter,include,exclude,number,kind string}{{"command","just:build","workflow:release","1","command"},{"workflow","workflow:release","just:build","2","workflow"}}{
  var b bytes.Buffer
  if e:=printTargets(&b,c,tc.filter);e!=nil{t.Fatal(e)}
  lines:=strings.Split(strings.TrimSpace(b.String()),"\n")
  if len(lines)!=2||!strings.Contains(lines[0],"TYPE")||strings.Contains(b.String(),tc.exclude){t.Fatal(b.String())}
  fields:=strings.Fields(lines[1]);if len(fields)<3||fields[0]!=tc.number||fields[1]!=tc.kind||fields[2]!=tc.include{t.Fatal(b.String())}
  target,e:=resolveTarget(c,tc.number);if e!=nil||target.slug!=tc.include{t.Fatal(target,e)}
 }
 var b bytes.Buffer;if e:=printTargets(&b,c,"invalid");e==nil{t.Fatal("invalid filter accepted")}
 if e:=runWeb([]string{"--filter","workflow"});e==nil{t.Fatal("filter without list accepted")}
}
