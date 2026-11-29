package ai
import("context";"encoding/json";"net/http";"net/http/httptest";"testing")
func TestHTTPFreePromptIsNotConstrained(t *testing.T){
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){var body map[string]any;if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil{t.Error(e)};if _,ok:=body["response_format"];ok{t.Error("free prompt constrained to JSON")};if _,ok:=body["format"];ok{t.Error("free prompt constrained to JSON")};w.Write([]byte(`{"choices":[{"message":{"content":"plain text answer"}}]}`))}));defer srv.Close()
 s:=Defaults();s.Provider="openai-compatible";p:=&HTTPProvider{settings:s,endpoint:srv.URL};out,e:=p.Prompt(context.Background(),"Say hello",nil);if e!=nil||out!="plain text answer"{t.Fatal(out,e)}
}
