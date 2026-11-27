package main
import("fmt";"os";"path/filepath";"github.com/r14r/command-studio/internal/config")
func rejectLegacyCatalog(root,path string)error{
 if _,e:=os.Lstat(path);os.IsNotExist(e){old:=filepath.Join(root,"wizard.yaml");if _,e=os.Lstat(old);e==nil{return fmt.Errorf("legacy configuration %s; run command-studio migrate -r %q",old,root)}else if !os.IsNotExist(e){return e}}
 return nil
}
func rejectLegacySidecars(jf string,c *config.Config)error{
 if c!=nil&&c.Version==3{return nil}
 old,e:=config.FindLegacy(jf);if e!=nil{return e};if old!=""{return fmt.Errorf("legacy configuration %s; run command-studio migrate before launching or synchronizing",old)};return nil
}
