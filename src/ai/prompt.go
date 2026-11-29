package ai

import("context";"encoding/json";"fmt";"net/http";"strings";"time")
type promptProvider interface{Prompt(context.Context,string,func(int,int))(string,error)}
type promptEvent struct{Step string `json:"step"`;Status string `json:"status"`;Detail string `json:"detail,omitempty"`;Duration float64 `json:"duration"`;Completed int `json:"completed"`;Total int `json:"total"`;Current int `json:"current,omitempty"`;Limit int `json:"limit,omitempty"`}
func(a *Admin)streamPrompt(w http.ResponseWriter,r *http.Request){
 var req struct{Model string `json:"model"`;Prompt string `json:"prompt"`}
 if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,65536)).Decode(&req);e!=nil||strings.TrimSpace(req.Prompt)==""{http.Error(w,"nonempty prompt required",400);return}
 if !a.testMu.TryLock(){http.Error(w,"another inference is active",409);return};defer a.testMu.Unlock()
 f,ok:=w.(http.Flusher);if !ok{http.Error(w,"stream unavailable",500);return}
 ctx,cancel:=context.WithCancel(r.Context());defer cancel()
 w.Header().Set("Content-Type","application/x-ndjson");w.WriteHeader(200);f.Flush()
 enc:=json.NewEncoder(w);done:=0;start:=time.Now()
 emit:=func(e promptEvent){e.Completed=done;e.Total=5;if ctx.Err()!=nil{return};if err:=enc.Encode(e);err!=nil{cancel()};f.Flush()}
 step:=func(name string,fn func()(string,error))bool{emit(promptEvent{Step:name,Status:"running"});t:=time.Now();detail,e:=fn();status:="success";if e!=nil{status="failed";detail=e.Error()}else{done++};emit(promptEvent{Step:name,Status:status,Detail:detail,Duration:time.Since(t).Seconds()});return e==nil}
 finish:=func(ok bool){status:="failed";if ok{status="success"};emit(promptEvent{Step:"Overall",Status:status,Duration:time.Since(start).Seconds()})}
 var s Settings
 if !step("Load configuration",func()(string,error){var e error;s,e=Load(a.Dir);return "Provider: "+s.Provider,e}){finish(false);return}
 if !step("Resolve selected model",func()(string,error){for _,m:=range Models(a.Dir){if m.ID==req.Model&&m.Installed{s.Model=m.File;if s.Provider!="embedded"&&s.Provider!="llamacpp"{return "",fmt.Errorf("select embedded or llama.cpp provider for local GGUF prompts")};path,e:=ModelPath(a.Dir,s.Model);return path,e}};return "",fmt.Errorf("model not installed")}){finish(false);return}
 var p Provider
 if !step("Initialize provider",func()(string,error){var e error;p,e=Open(ctx,a.Dir,s);return "Model initialized",e}){if p!=nil{_ = p.Close()};finish(false);return}
 last:=time.Time{}
 ok=step("Generate response",func()(string,error){v,ok:=p.(promptProvider);if !ok{return "",fmt.Errorf("provider does not support free prompts")};return v.Prompt(ctx,req.Prompt,func(n,total int){if time.Since(last)>=150*time.Millisecond||n==total{last=time.Now();emit(promptEvent{Step:"Generate response",Status:"running",Current:n,Limit:total})}})})
 released:=step("Release provider",func()(string,error){return "Resources released",p.Close()});finish(ok&&released)
}
