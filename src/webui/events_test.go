package webui
import("testing";"net/http/httptest";"strings")
func TestCompletedRunEvent(t *testing.T){
 s:=&Server{};s.manager.runs=map[string]*Run{"r":{ID:"r",Status:"success",Output:"hello"}}
 w:=httptest.NewRecorder();s.events(w,httptest.NewRequest("GET","/api/events?id=r",nil))
 if w.Header().Get("Content-Type")!="text/event-stream"||!strings.Contains(w.Body.String(),"event: run")||!strings.Contains(w.Body.String(),"hello"){t.Fatalf("unexpected event: %s",w.Body.String())}
}
func TestSubscriberNotification(t *testing.T){
 m:=RunManager{runs:map[string]*Run{"r":{ID:"r"}}}
 ch,close,ok:=m.subscribe("r");if !ok{t.Fatal("missing subscription")};defer close()
 m.mu.Lock();m.notifyLocked("r");m.mu.Unlock()
 select{case <-ch:default:t.Fatal("missing update")}
}
