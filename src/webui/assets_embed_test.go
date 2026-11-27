//go:build embedded_ui

package webui
import("net/http/httptest";"testing";"strings")
func TestEmbeddedFrontend(t *testing.T){
 if e:=validateFrontend("");e!=nil{t.Fatal(e)}
 w:=httptest.NewRecorder();frontendHandler("").ServeHTTP(w,httptest.NewRequest("GET","/",nil))
 if w.Code!=200||!strings.Contains(w.Body.String(),"Command Studio"){t.Fatalf("unexpected embedded index: %d",w.Code)}
}
