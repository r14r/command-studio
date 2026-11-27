package webui
import("net/http";"net/http/httptest";"strings";"testing";"github.com/r14r/command-studio/internal/application")
func TestLocalAPI(t *testing.T){
 s:=&Server{Catalog:&application.Catalog{Commands:map[string]application.Command{}}}
 h:=s.Handler(t.TempDir())
 for _,x:=range []struct{method,url,host string;status int}{{"GET","/api/commands","localhost:8080",200},{"GET","/api/commands","evil.example",403},{"POST","/api/run","localhost:8080",403},{"GET","/api/command?id=test","localhost:8080",403}}{
 r:=httptest.NewRequest(x.method,x.url,strings.NewReader(""));r.Host=x.host;w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=x.status{t.Fatalf("%s got %d want %d",x.url,w.Code,x.status)}
 }
 _=http.MethodGet
}
