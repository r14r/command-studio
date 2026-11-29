package ai

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "os"
 "time"
)

type testEvent struct {
 Step string `json:"step"`
 Status string `json:"status"`
 Detail string `json:"detail,omitempty"`
 Duration float64 `json:"duration"`
}

const testPrompt = "Return JSON: {\"assignments\":[]}"

func testConfiguration(ctx context.Context,dir string,open func(context.Context,string,Settings)(Provider,error),emit func(testEvent)) {
 total:=time.Now()
 step:=func(name string,fn func()(string,error))bool{
  emit(testEvent{Step:name,Status:"running"})
  start:=time.Now()
  detail,err:=fn()
  if err==nil{err=ctx.Err()}
  status:="success"
  if err!=nil{status="failed";if ctx.Err()!=nil{status="cancelled"};detail=err.Error()}
  emit(testEvent{Step:name,Status:status,Detail:detail,Duration:time.Since(start).Seconds()})
  return err==nil
 }
 finish:=func(ok bool){status:="success";if !ok{status="failed";if ctx.Err()!=nil{status="cancelled"}};emit(testEvent{Step:"Overall",Status:status,Duration:time.Since(total).Seconds()})}
 var s Settings
 if !step("Load saved configuration",func()(string,error){var e error;s,e=Load(dir);if e!=nil{return "",e};return fmt.Sprintf("Provider: %s\nModel: %s\nEnabled: %t\nContext: %d tokens\nMax output: %d tokens\nGeneration timeout: %ds",s.Provider,s.Model,s.Enabled,s.ContextSize,s.MaxTokens,s.Timeout),nil}){finish(false);return}
 if !step("Validate configuration",func()(string,error){return "Configuration is valid",s.Validate()}){finish(false);return}
 if s.Provider=="rules"{ok:=step("Check rules provider",func()(string,error){return "Deterministic rules available; no model inference required.",nil});finish(ok);return}
 if !step("Check model and provider",func()(string,error){
  if s.Provider=="embedded"&&!EmbeddedAvailable(){return "",fmt.Errorf("embedded inference unavailable; run just install-ai")}
  if s.Provider=="embedded"||s.Provider=="llamacpp"{path,e:=ModelPath(dir,s.Model);if e!=nil{return "",e};info,e:=os.Stat(path);if e!=nil{return "",e};if !info.Mode().IsRegular()||info.Size()<4{return "",fmt.Errorf("invalid model file: %s",path)};return fmt.Sprintf("Model path: %s\nSize: %d bytes",path,info.Size()),nil}
  return "Endpoint: "+s.Endpoint,nil
 }){finish(false);return}
 var p Provider
 if !step("Initialize provider",func()(string,error){var e error;p,e=open(ctx,dir,s);return "Provider initialized (remote model loading may occur during inference)",e}){if p!=nil{_ = p.Close()};finish(false);return}
 var raw string
 ok:=step("Run inference",func()(string,error){var e error;raw,e=p.Generate(ctx,testPrompt);return "Prompt: "+testPrompt+"\nResponse:\n"+raw,e})
 if ok{ok=step("Validate response",func()(string,error){
  var result struct{Assignments []json.RawMessage `json:"assignments"`}
  if e:=json.Unmarshal([]byte(raw),&result);e!=nil{return "",fmt.Errorf("invalid response JSON: %w",e)}
  if result.Assignments==nil||len(result.Assignments)!=0{return "",fmt.Errorf("expected an empty assignments array")}
  return "Valid JSON with an empty assignments array",nil
 })}
 released:=step("Release provider",func()(string,error){return "Provider closed",p.Close()})
 finish(ok&&released)
}

func(a *Admin)streamTest(w http.ResponseWriter,r *http.Request){
 if !a.testMu.TryLock(){http.Error(w,"Configuration test already running",http.StatusConflict);return};defer a.testMu.Unlock()
 flusher,ok:=w.(http.Flusher);if !ok{http.Error(w,"Streaming unavailable",500);return}
 w.Header().Set("Content-Type","application/x-ndjson; charset=utf-8")
 w.Header().Set("Cache-Control","no-store")
 w.WriteHeader(200);flusher.Flush()
 ctx,cancel:=context.WithCancel(r.Context());defer cancel()
 encoder:=json.NewEncoder(w)
 testConfiguration(ctx,a.Dir,Open,func(event testEvent){if ctx.Err()!=nil{return};if e:=encoder.Encode(event);e!=nil{cancel();return};flusher.Flush()})
}
