package webui
import("bytes";"encoding/json";"mime/multipart";"net/http/httptest";"os";"path/filepath";"testing";"github.com/r14r/command-studio/src/application")
func TestUpload(t *testing.T){
 s:=Server{Root:t.TempDir(),Catalog:&application.Catalog{}}
 h:=s.Handler("");if s.manager.db!=nil{defer s.manager.db.Close()}
 var b bytes.Buffer;m:=multipart.NewWriter(&b);p,e:=m.CreateFormFile("file","example.txt");if e!=nil{t.Fatal(e)};p.Write([]byte("example"));m.Close()
 r:=httptest.NewRequest("POST","/api/upload",&b);r.Host="localhost";r.Header.Set("Content-Type",m.FormDataContentType());r.Header.Set("X-Studio-Request","1")
 w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 var result map[string]string;if e=json.Unmarshal(w.Body.Bytes(),&result);e!=nil{t.Fatal(e)};data,e:=os.ReadFile(filepath.Join(s.Root,result["path"]));if e!=nil||string(data)!="example"{t.Fatal(e,string(data))}
}
