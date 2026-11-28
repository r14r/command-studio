package ai
import("context";"testing")
func TestEmbeddedProviderSettings(t *testing.T){s:=Defaults();s.Provider="embedded";s.Runtime="";s.Endpoint="";if e:=s.Validate();e!=nil{t.Fatal(e)};s.Model="../outside.gguf";if s.Validate()==nil{t.Fatal("accepted external model path")}}
func TestEmbeddedUnavailable(t *testing.T){if EmbeddedAvailable(){t.Skip("embedded build")};s:=Defaults();s.Provider="embedded";if _,e:=Open(context.Background(),t.TempDir(),s);e==nil{t.Fatal("expected unavailable provider")}}
