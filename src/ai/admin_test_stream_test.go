package ai

import (
 "context"
 "encoding/json"
 "errors"
 "net/http/httptest"
 "strings"
 "testing"
)

type testFakeProvider struct{raw string; err error; closed bool}
func(p *testFakeProvider)Generate(context.Context,string)(string,error){return p.raw,p.err}
func(p *testFakeProvider)Close()error{p.closed=true;return nil}
func TestConfigurationStages(t *testing.T){
 for _,tc:=range []struct{name,raw string;err error;want string}{{"valid",`{"assignments":[]}`,nil,"success"},{"invalid",`{}`,nil,"failed"},{"inference error","",errors.New("test failure"),"failed"}}{
  t.Run(tc.name,func(t *testing.T){
   dir:=t.TempDir();s:=Defaults();s.Provider="ollama";if e:=Save(dir,s);e!=nil{t.Fatal(e)}
   p:=&testFakeProvider{raw:tc.raw,err:tc.err};var events []testEvent
   testConfiguration(context.Background(),dir,func(context.Context,string,Settings)(Provider,error){return p,nil},func(e testEvent){events=append(events,e)})
   if len(events)<2||events[0].Status!="running"||events[len(events)-1].Step!="Overall"||events[len(events)-1].Status!=tc.want||!p.closed{t.Fatal(events,p.closed)}
  })
 }
}
func TestConfigurationStreamRules(t *testing.T){
 a:=&Admin{Dir:t.TempDir()};s:=Defaults();s.Provider="rules";if e:=Save(a.Dir,s);e!=nil{t.Fatal(e)}
 r:=httptest.NewRequest("POST","/api/test/stream",strings.NewReader("{}"));r.Host="localhost:8081";r.Header.Set("Content-Type","application/json");r.Header.Set("X-Studio-Request","1")
 w:=httptest.NewRecorder();a.Handler().ServeHTTP(w,r)
 if w.Code!=200||!strings.HasPrefix(w.Header().Get("Content-Type"),"application/x-ndjson"){t.Fatal(w.Code,w.Body.String())}
 lines:=strings.Split(strings.TrimSpace(w.Body.String()),"\n");var final testEvent
 if e:=json.Unmarshal([]byte(lines[len(lines)-1]),&final);e!=nil||final.Step!="Overall"||final.Status!="success"{t.Fatal(final,e)}
}
