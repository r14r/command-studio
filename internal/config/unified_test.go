package config
import("testing";"os";"path/filepath";"gopkg.in/yaml.v3";"strings")
func TestUnifiedRoundTrip(t *testing.T){p:=filepath.Join(t.TempDir(),"studio.yaml");b:=[]byte("version: 3\nrecipes: {}\napplications:\n  cli:\n    executable: [python3]\ncommands:\n  run:\n    application: cli\n");if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)};c,e:=Read(p);if e!=nil{t.Fatal(e)};out,e:=yaml.Marshal(c);if e!=nil||!strings.Contains(string(out),"applications:")||!strings.Contains(string(out),"commands:"){t.Fatal(string(out),e)}}
