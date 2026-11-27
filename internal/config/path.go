package config
import("os";"path/filepath";"strings")
func sidecarName(jf string)string{name:=filepath.Base(jf);if strings.EqualFold(name,"justfile")||strings.EqualFold(name,".justfile"){return "justfile"};return name}
func DefaultPath(jf string)string{return filepath.Join(filepath.Dir(jf),"studio.yaml")}
func LegacyPaths(jf string)[]string{return []string{filepath.Join(filepath.Dir(jf),"studio."+sidecarName(jf)+".yaml"),filepath.Join(filepath.Dir(jf),"wizard."+sidecarName(jf)+".yaml"),jf+".wizard.yaml",jf+".wizard",jf+".studio"}}
func ExistingPath(jf string)string{return DefaultPath(jf)}
func CatalogPath(root string)string{return filepath.Join(root,"studio.yaml")}
func FindLegacy(jf string)(string,error){var found string;for _,p:=range LegacyPaths(jf){if _,e:=os.Lstat(p);e==nil{if found!=""{return "", &os.PathError{Op:"multiple legacy configurations; retain one in the project directory before migration",Path:p,Err:os.ErrExist}};found=p}else if !os.IsNotExist(e){return "",e}};return found,nil}
