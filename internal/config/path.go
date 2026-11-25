package config
import("os";"path/filepath";"strings")
// DefaultPath gives the canonical sidecar for a conventional Justfile, and a
// distinct sidecar for explicitly named alternative Justfiles.
func DefaultPath(jf string)string{
 name:=filepath.Base(jf)
 if strings.EqualFold(name,"justfile")||strings.EqualFold(name,".justfile"){return filepath.Join(filepath.Dir(jf),"wizard.justfile.yaml")}
 return filepath.Join(filepath.Dir(jf),"wizard."+name+".yaml")
}
func ExistingPath(jf string)string{
 p:=DefaultPath(jf);if _,e:=os.Lstat(p);!os.IsNotExist(e){return p}
 if _,e:=os.Lstat(jf+".wizard");e==nil{return jf+".wizard"};return p
}
