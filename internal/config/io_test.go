package config
import("testing";"os";"path/filepath")
func TestReadSettings(t *testing.T){
 p:=filepath.Join(t.TempDir(),"justfile.wizard")
 if e:=os.WriteFile(p,[]byte("version: 1\nwizard:\n  sidebar:\n    show_icons: false\n  window:\n    width: 1000\nrecipes: {}\n"),0600);e!=nil{t.Fatal(e)}
 c,e:=Read(p);if e!=nil{t.Fatal(e)};if Enabled(c.Wizard.Sidebar.ShowIcons,true)||c.Wizard.Window.Width!=1000{t.Fatal("settings not decoded")}
}
func TestUnknownSettings(t *testing.T){
 p:=filepath.Join(t.TempDir(),"justfile.wizard");if e:=os.WriteFile(p,[]byte("version: 1\nwizard:\n  typo: true\n"),0600);e!=nil{t.Fatal(e)}
 if _,e:=Read(p);e==nil{t.Fatal("unknown settings accepted")}
}
