package config
import("bytes";"fmt";"io";"os";"path/filepath";"gopkg.in/yaml.v3")
func Read(path string)(*Config,error){return read(path,false)}
func ReadLegacy(path string)(*Config,error){return read(path,true)}
func read(path string,legacy bool)(*Config,error){
 b,e:=os.ReadFile(path);if os.IsNotExist(e){return nil,nil};if e!=nil{return nil,e}
 d:=yaml.NewDecoder(bytes.NewReader(b));var node,extra yaml.Node
 if e=d.Decode(&node);e!=nil{return nil,e};if e=d.Decode(&extra);e!=io.EOF{return nil,fmt.Errorf("%s: expected one YAML document",path)}
 if len(node.Content)!=1||node.Content[0].Kind!=yaml.MappingNode{return nil,fmt.Errorf("%s: expected mapping",path)}
 fields:=node.Content[0].Content;seen:=map[string]bool{}
 for i:=0;i<len(fields);i+=2{
  k:=fields[i];if legacy&&k.Value=="wizard"{k.Value="studio"}
  if seen[k.Value]{return nil,fmt.Errorf("%s: duplicate key %s",path,k.Value)};seen[k.Value]=true
  switch k.Value{case "version","studio","groups","defaults","patterns","recipes","applications","commands","parameters","providers","workflows","imports":default:return nil,fmt.Errorf("%s: unknown key %s",path,k.Value)}
 }
 b,e=yaml.Marshal(&node);if e!=nil{return nil,e};d=yaml.NewDecoder(bytes.NewReader(b));d.KnownFields(true)
 var c Config;if e=d.Decode(&c);e!=nil{return nil,fmt.Errorf("%s: %w",path,e)}
 if c.Version!=3&&c.Version!=2&&!(legacy&&c.Version==1){return nil,fmt.Errorf("%s: unsupported studio version %d; run migrate",path,c.Version)}
 if c.Recipes==nil{c.Recipes=map[string]Recipe{}};if c.Groups==nil{c.Groups=map[string]Group{}}
 return &c,nil
}
func WriteAtomic(path string,data []byte,mode os.FileMode)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".studio-*");if e!=nil{return e};defer os.Remove(f.Name())
 if e=f.Chmod(mode.Perm());e==nil{_,e=f.Write(data)};ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce};return os.Rename(f.Name(),path)
}
