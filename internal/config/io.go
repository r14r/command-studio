package config
import("bytes";"fmt";"io";"os";"path/filepath";"gopkg.in/yaml.v3")
func Read(path string)(*Config,error){
 b,e:=os.ReadFile(path);if os.IsNotExist(e){return nil,nil};if e!=nil{return nil,e}
 // Normalize the legacy top-level settings key without weakening strict decoding.
 var node yaml.Node
 if e=yaml.Unmarshal(b,&node);e!=nil{return nil,e}
 if len(node.Content)==1&&node.Content[0].Kind==yaml.MappingNode{
  fields:=node.Content[0].Content;legacy,modern:=-1,-1
  for i:=0;i<len(fields);i+=2{switch fields[i].Value{case "wizard":legacy=i;case "studio":modern=i}}
  if legacy>=0&&modern>=0{return nil,fmt.Errorf("%s: conflicting studio and legacy settings",path)}
  if legacy>=0{
   // Validate original document count before re-encoding.
   original:=yaml.NewDecoder(bytes.NewReader(b));var first,extra yaml.Node
   if e=original.Decode(&first);e!=nil{return nil,e};if e=original.Decode(&extra);e!=io.EOF{return nil,fmt.Errorf("%s: expected one YAML document",path)}
   fields[legacy].Value="studio";b,e=yaml.Marshal(&node);if e!=nil{return nil,e}
  }
 }
 d:=yaml.NewDecoder(bytes.NewReader(b));d.KnownFields(true)
 var c Config;if e=d.Decode(&c);e!=nil{return nil,fmt.Errorf("%s: %w",path,e)}
 var extra any;if e=d.Decode(&extra);e!=io.EOF{return nil,fmt.Errorf("%s: expected one YAML document",path)}
 if c.Version!=1{return nil,fmt.Errorf("%s: unsupported studio version %d",path,c.Version)}
 if c.Recipes==nil{c.Recipes=map[string]Recipe{}};if c.Groups==nil{c.Groups=map[string]Group{}}
 return &c,nil
}
func WriteAtomic(path string,data []byte,mode os.FileMode)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".studio-*");if e!=nil{return e};defer os.Remove(f.Name())
 if e=f.Chmod(mode.Perm());e==nil{_,e=f.Write(data)};ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce};return os.Rename(f.Name(),path)
}
