package config
import("bytes";"fmt";"io";"os";"path/filepath";"gopkg.in/yaml.v3")
func Read(path string)(*Config,error){
 b,e:=os.ReadFile(path);if os.IsNotExist(e){return nil,nil};if e!=nil{return nil,e}
 d:=yaml.NewDecoder(bytes.NewReader(b));d.KnownFields(true)
 var c Config;if e=d.Decode(&c);e!=nil{return nil,fmt.Errorf("%s: %w",path,e)}
 var extra any;if e=d.Decode(&extra);e!=io.EOF{return nil,fmt.Errorf("%s: expected one YAML document",path)}
 if c.Version!=1{return nil,fmt.Errorf("%s: unsupported wizard version %d",path,c.Version)}
 if c.Recipes==nil{c.Recipes=map[string]Recipe{}};if c.Groups==nil{c.Groups=map[string]Group{}}
 return &c,nil
}
func WriteAtomic(path string,data []byte,mode os.FileMode)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".wizard-*");if e!=nil{return e};defer os.Remove(f.Name())
 if e=f.Chmod(mode.Perm());e==nil{_,e=f.Write(data)};ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce};return os.Rename(f.Name(),path)
}
