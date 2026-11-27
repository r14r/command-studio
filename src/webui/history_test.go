package webui
import("testing";"time")
func TestHistoryRoundTrip(t *testing.T){root:=t.TempDir();var m RunManager;m.init(root);if m.initErr!=nil{t.Fatal(m.initErr)};r:=&Run{ID:"test",Status:"running",Started:time.Now(),Fingerprint:"hash",Definition:"def"};if e:=m.persist(r);e!=nil{t.Fatal(e)};m.db.Close();var next RunManager;next.init(root);if next.initErr!=nil{t.Fatal(next.initErr)};defer next.db.Close();got,ok:=next.get("test");if !ok||got.Status!="interrupted"||got.Fingerprint!="hash"{t.Fatalf("%+v",got)}}
