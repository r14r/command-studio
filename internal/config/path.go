package config
import("os";"path/filepath";"strings")
func sidecarName(jf string)string{name:=filepath.Base(jf);if strings.EqualFold(name,"justfile")||strings.EqualFold(name,".justfile"){return "justfile"};return name}
func DefaultPath(jf string)string{return filepath.Join(filepath.Dir(jf),"studio."+sidecarName(jf)+".yaml")}
func LegacyPaths(jf string)[]string{return []string{filepath.Join(filepath.Dir(jf),"wizard."+sidecarName(jf)+".yaml"),jf+".wizard.yaml",jf+".wizard",jf+".studio"}}
func ExistingPath(jf string)string{p:=DefaultPath(jf);if _,e:=os.Lstat(p);!os.IsNotExist(e){return p};for _,old:=range LegacyPaths(jf){if _,e:=os.Lstat(old);!os.IsNotExist(e){return old}};return p}
func CatalogPath(root string)string{p:=filepath.Join(root,"studio.yaml");if _,e:=os.Lstat(p);!os.IsNotExist(e){return p};return filepath.Join(root,"wizard.yaml")}
