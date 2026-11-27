package config
import("os";"path/filepath";"testing")
func TestLegacyStudioCompatibility(t *testing.T){root:=t.TempDir();jf:=filepath.Join(root,"justfile");old:=filepath.Join(root,"wizard.justfile.yaml");if e:=os.WriteFile(old,[]byte("version: 1\nwizard:\n  title: Legacy\nrecipes: {}\n"),0600);e!=nil{t.Fatal(e)};if ExistingPath(jf)!=filepath.Join(root,"studio.yaml"){t.Fatal("legacy discovery")};cfg,e:=ReadLegacy(old);if e!=nil||cfg.Studio.Title!="Legacy"{t.Fatal(cfg,e)};if CatalogPath(root)!=filepath.Join(root,"studio.yaml"){t.Fatal("catalog fallback")}}
