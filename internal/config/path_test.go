package config
import("testing";"path/filepath";"os")
func TestUnifiedPath(t *testing.T){dir:=t.TempDir();jf:=filepath.Join(dir,"Justfile");p:=filepath.Join(dir,"studio.yaml");if DefaultPath(jf)!=p||ExistingPath(jf)!=p||CatalogPath(dir)!=p{t.Fatal("canonical path")};old:=LegacyPaths(jf)[0];if e:=os.WriteFile(old,nil,0600);e!=nil{t.Fatal(e)};if ExistingPath(jf)!=p{t.Fatal("legacy auto-discovery")};if got,e:=FindLegacy(jf);e!=nil||got!=old{t.Fatal(got,e)}}
