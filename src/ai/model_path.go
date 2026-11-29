package ai

import (
 "fmt"
 "os"
 "path/filepath"
)

// ModelDir is the canonical shared directory for standalone GGUF weights.
// DIR_MODELS_GGUF takes priority over the Command Studio legacy override.
// The shared root defaults to $HOME/shared/models.
func ModelDir()(string,error){
 if value:=os.Getenv("DIR_MODELS_GGUF");value!=""{
  if !filepath.IsAbs(value){return "",fmt.Errorf("DIR_MODELS_GGUF must be absolute")}
  return filepath.Clean(value),nil
 }
 if value:=os.Getenv("COMMAND_STUDIO_MODELS_DIR");value!=""{
  if !filepath.IsAbs(value){return "",fmt.Errorf("COMMAND_STUDIO_MODELS_DIR must be absolute")}
  return filepath.Clean(value),nil
 }
 root:=os.Getenv("DIR_MODELS_ROOT")
 if root==""{
  home,e:=os.UserHomeDir();if e!=nil{return "",e}
  root=filepath.Join(home,"shared","models")
 }
 if !filepath.IsAbs(root){return "",fmt.Errorf("DIR_MODELS_ROOT must be absolute")}
 return filepath.Join(filepath.Clean(root),"gguf"),nil
}

// ModelPath prefers canonical weights, then older shared weights, then old
// installation-local downloads. It never relocates or deletes model files.
func ModelPath(dataDir,name string)(string,error){
 if filepath.Base(name)!=name||name=="."||name==".."||name==""{return "",fmt.Errorf("invalid model filename")}
 dir,e:=ModelDir();if e!=nil{return "",e}
 shared:=filepath.Join(dir,name)
 if info,e:=os.Stat(shared);e==nil{if !info.Mode().IsRegular(){return "",fmt.Errorf("model is not a regular file: %s",shared)};return shared,nil}else if !os.IsNotExist(e){return "",e}
 // Before DIR_MODELS_GGUF, standalone GGUF files lived under huggingface/gguf.
 root:=filepath.Dir(dir)
 if value:=os.Getenv("DIR_MODELS_ROOT");value!=""{root=value}else if home,e:=os.UserHomeDir();e==nil{root=filepath.Join(home,"shared","models")}
 if filepath.IsAbs(root){
  oldShared:=filepath.Join(root,"huggingface","gguf",name)
  if info,e:=os.Stat(oldShared);e==nil{
   if !info.Mode().IsRegular(){return "",fmt.Errorf("model is not a regular file: %s",oldShared)}
   return oldShared,nil
  }else if !os.IsNotExist(e){return "",e}
 }
 old:=filepath.Join(dataDir,"models",name)
 if info,e:=os.Stat(old);e==nil&&info.Mode().IsRegular(){return old,nil}
 return shared,nil
}
