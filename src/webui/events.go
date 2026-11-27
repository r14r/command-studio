package webui

import (
 "encoding/json"
 "fmt"
 "net/http"
 "time"
)

// A buffered wake-up channel coalesces writes; each subscriber gets the latest
// complete snapshot, including bounded output, even after a reconnect.
func(m *RunManager) notifyLocked(id string) {
 for ch:=range m.subscribers[id] {select {case ch<-struct{}{}:default:}}
}
func(m *RunManager) subscribe(id string)(chan struct{},func(),bool){
 m.mu.Lock();defer m.mu.Unlock()
 if _,ok:=m.runs[id];!ok{return nil,nil,false}
 ch:=make(chan struct{},1)
 if m.subscribers==nil{m.subscribers=map[string]map[chan struct{}]struct{}{}}
 if m.subscribers[id]==nil{m.subscribers[id]=map[chan struct{}]struct{}{}}
 m.subscribers[id][ch]=struct{}{}
 return ch,func(){m.mu.Lock();defer m.mu.Unlock();delete(m.subscribers[id],ch);if len(m.subscribers[id])==0{delete(m.subscribers,id)}},true
}
func(s *Server) events(w http.ResponseWriter,r *http.Request){
 id:=r.URL.Query().Get("id")
 ch,unsubscribe,ok:=s.manager.subscribe(id);if !ok{http.NotFound(w,r);return};defer unsubscribe()
 flusher,ok:=w.(http.Flusher);if !ok{http.Error(w,"streaming unsupported",500);return}
 w.Header().Set("Content-Type","text/event-stream")
 w.Header().Set("Cache-Control","no-cache, no-transform")
 w.Header().Set("X-Accel-Buffering","no")
 controller:=http.NewResponseController(w)
 send:=func()(bool,error){
  run,ok:=s.manager.get(id);if !ok{return true,nil}
  data,e:=json.Marshal(run);if e!=nil{return true,e}
  _=controller.SetWriteDeadline(time.Now().Add(10*time.Second))
  _,e=fmt.Fprintf(w,"event: run\ndata: %s\n\n",data);if e!=nil{return true,e}
  flusher.Flush()
  return run.Status!="running",nil
 }
 done,e:=send();if done||e!=nil{return}
 heartbeat:=time.NewTicker(15*time.Second);defer heartbeat.Stop()
 // Coalesce high-frequency process writes without polling process state.
 interval:=time.NewTicker(100*time.Millisecond);defer interval.Stop()
 dirty:=false
 for {select{
 case <-r.Context().Done():return
 case <-ch:dirty=true
 case <-interval.C:if dirty{dirty=false;done,e=send();if done||e!=nil{return}}
 case <-heartbeat.C:_=controller.SetWriteDeadline(time.Now().Add(10*time.Second));if _,e=fmt.Fprint(w,": keepalive\n\n");e!=nil{return};flusher.Flush()
 }}
}
