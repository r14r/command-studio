package ai
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"net/http";"os";"path/filepath";"strings";"time")
type Model struct{ID string `json:"id"`; Repository string `json:"repository"`; File string `json:"file"`; Installed bool `json:"installed"`}
func Models(dir string)[]Model{
 list:=[]Model{{ID:"qwen2.5-1.5b",Repository:"Qwen/Qwen2.5-1.5B-Instruct-GGUF",File:"qwen2.5-1.5b-instruct-q4_k_m.gguf"},{ID:"qwen2.5-0.5b",Repository:"Qwen/Qwen2.5-0.5B-Instruct-GGUF",File:"qwen2.5-0.5b-instruct-q4_k_m.gguf"}}
 if c,e:=loadCatalog(dir);e==nil{for _,p:=range c.Models{if p.Repository!=""&&hfRepoPattern.MatchString(p.Repository)&&hfFilePattern.MatchString(p.Model){list=append(list,Model{ID:p.ID,Repository:p.Repository,File:p.Model})}}};for i:=range list{path,err:=ModelPath(dir,list[i].File);if err!=nil{continue};info,e:=os.Stat(path);list[i].Installed=e==nil&&info.Mode().IsRegular()&&info.Size()>4};return list
}
func Download(ctx context.Context,dir,id string,progress func(int64,int64))error{
 var m Model;for _,v:=range Models(dir){if v.ID==id{m=v;break}};if m.ID==""{return fmt.Errorf("unknown model")};if m.Installed{return nil} // reuse canonical or legacy GGUF without downloading
 client:=&http.Client{Timeout:45*time.Minute}
 // Resolve a commit and its LFS SHA-256 before downloading immutable weights.
 req,e:=http.NewRequestWithContext(ctx,"GET","https://huggingface.co/api/models/"+m.Repository+"?blobs=true",nil);if e!=nil{return e};resp,e:=client.Do(req);if e!=nil{return e}
 var meta struct{SHA string `json:"sha"`;Siblings []struct{Name string `json:"rfilename"`;LFS *struct{SHA string `json:"sha256"`;Size int64 `json:"size"`} `json:"lfs"`} `json:"siblings"`}
 if resp.StatusCode!=200{resp.Body.Close();return fmt.Errorf("model metadata HTTP %d",resp.StatusCode)};e=json.NewDecoder(io.LimitReader(resp.Body,4<<20)).Decode(&meta);resp.Body.Close();if e!=nil{return e}
 revision,e:=hex.DecodeString(meta.SHA);if e!=nil||len(revision)!=20{return fmt.Errorf("invalid model revision")}
 var sum string;var size int64;for _,v:=range meta.Siblings{if v.Name==m.File&&v.LFS!=nil{sum=v.LFS.SHA;size=v.LFS.Size}}
 digest,e:=hex.DecodeString(sum);if e!=nil||len(digest)!=32||size<4||size>4<<30{return fmt.Errorf("model checksum or size unavailable")}
 dest,e:=ModelDir();if e!=nil{return e};if e=os.MkdirAll(dest,0700);e!=nil{return e}
 req,e=http.NewRequestWithContext(ctx,"GET","https://huggingface.co/"+m.Repository+"/resolve/"+meta.SHA+"/"+m.File,nil);if e!=nil{return e};resp,e=client.Do(req);if e!=nil{return e};defer resp.Body.Close();if resp.StatusCode!=200{return fmt.Errorf("download HTTP %d",resp.StatusCode)}
 f,e:=os.CreateTemp(dest,".download-");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 h:=sha256.New();w:=io.MultiWriter(f,h);buf:=make([]byte,128<<10);var total int64
 for{n,err:=resp.Body.Read(buf);if n>0{total+=int64(n);if total>size{return fmt.Errorf("download exceeds expected size")};if _,e=w.Write(buf[:n]);e!=nil{return e};if progress!=nil{progress(total,size)}};if err==io.EOF{break};if err!=nil{return err}}
 if total!=size||!strings.EqualFold(hex.EncodeToString(h.Sum(nil)),sum){return fmt.Errorf("model checksum mismatch")};if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e};return os.Rename(f.Name(),filepath.Join(dest,m.File))
}
