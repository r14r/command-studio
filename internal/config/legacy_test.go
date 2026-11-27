package config
import("os";"path/filepath";"testing")
func TestLegacyStudioCompatibility(t *testing.T){root:=t.TempDir();jf:=filepath.Join(root,"justfile");old:=filepath.Join(root,"wizard.justfile.yaml");if e:=os.WriteFile(old,[]byte("version: 1\nwizard:\n  title: Legacy\nrecipes: {}\n"),0600);e!=nil{t.Fatal(e)};if ExistingPath(jf)!=old{t.Fatal("legacy discovery")};cfg,e:=Read(old);if e!=nil||cfg.Studio.Title!="Legacy"{t.Fatal(cfg,e)};if CatalogPath(root)!=filepath.Join(root,"wizard.yaml"){t.Fatal("catalog fallback")}}
