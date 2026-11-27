package migration
import("bytes";"context";"fmt";"os";"os/exec";"path/filepath";"time";"github.com/r14r/command-studio/internal/config";"github.com/r14r/command-studio/internal/model")
type Snapshot struct{ Data []byte; Mode os.FileMode; Exists bool }
func Capture(path string)(Snapshot,error){
 info,e:=os.Lstat(path);if os.IsNotExist(e){return Snapshot{},nil};if e!=nil{return Snapshot{},e}
 if !info.Mode().IsRegular(){return Snapshot{},fmt.Errorf("not a regular file: %s",path)}
 b,e:=os.ReadFile(path);return Snapshot{Data:b,Mode:info.Mode().Perm(),Exists:true},e
}
func(s Snapshot)Verify(path string)error{
 now,e:=Capture(path);if e!=nil{return e}
 if now.Exists!=s.Exists||now.Mode!=s.Mode||!bytes.Equal(now.Data,s.Data){return fmt.Errorf("file changed during operation: %s",path)};return nil
}
func Backup(path string,s Snapshot)error{
 if !s.Exists{return fmt.Errorf("cannot back up missing file: %s",path)}
 f,e:=os.OpenFile(path+".bak",os.O_WRONLY|os.O_CREATE|os.O_EXCL,s.Mode);if e!=nil{return e}
 _,e=f.Write(s.Data);if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e!=nil{_ = os.Remove(path+".bak")};return e
}
func Save(path string,old Snapshot,data []byte)error{
 if e:=old.Verify(path);e!=nil{return e}
 mode:=os.FileMode(0600);if old.Exists{mode=old.Mode}
 return config.WriteAtomic(path,data,mode)
}
func Prepare(root,jf string,old Snapshot,rs []model.Recipe)([]byte,error){
 updated,e:=Strip(old.Data,rs);if e!=nil{return nil,e}
 tmp,e:=os.CreateTemp(filepath.Dir(jf),".studio-validate-*");if e!=nil{return nil,e};defer os.Remove(tmp.Name())
 _,e=tmp.Write(updated);ce:=tmp.Close();if e!=nil{return nil,e};if ce!=nil{return nil,ce}
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,"just","--justfile",tmp.Name(),"--working-directory",root,"--dump","--dump-format","json");cmd.Dir=root
 if out,e:=cmd.CombinedOutput();e!=nil{return nil,fmt.Errorf("proposed Justfile rejected: %w: %s",e,out)}
 return updated,nil
}
func Commit(jf,path string,source,sidecar Snapshot,updated,data []byte)error{
 if e:=source.Verify(jf);e!=nil{return e};if e:=sidecar.Verify(path);e!=nil{return e}
 if e:=Backup(jf,source);e!=nil{return fmt.Errorf("create backup: %w",e)}
 if e:=Save(path,sidecar,data);e!=nil{return e}
 if e:=Save(jf,source,updated);e!=nil{
  current,check:=Capture(path);if check!=nil||!current.Exists||!bytes.Equal(current.Data,data){return fmt.Errorf("source write failed: %v; sidecar changed, backup retained",e)}
  var rollback error;if sidecar.Exists{rollback=Save(path,current,sidecar.Data)}else{rollback=os.Remove(path)}
  if rollback!=nil{return fmt.Errorf("source write failed: %v; sidecar rollback failed: %v",e,rollback)}
  return fmt.Errorf("source write failed, sidecar restored: %w",e)
 };return nil
}
