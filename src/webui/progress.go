package webui
import("encoding/json";"io";"strings";"sync")
type Progress struct{Current int `json:"current"`;Total int `json:"total"`;Message string `json:"message"`}
type progressWriter struct{mu sync.Mutex;out io.Writer;pending string;update func(Progress)}
func(w *progressWriter)Write(p []byte)(int,error){w.mu.Lock();defer w.mu.Unlock();n,e:=w.out.Write(p);w.pending+=string(p);for{line,rest,ok:=strings.Cut(w.pending,"\n");if !ok{break};w.pending=rest;var event struct{Type string `json:"type"`;Progress};if json.Unmarshal([]byte(line),&event)==nil&&event.Type=="progress"&&event.Total>0&&event.Current>=0&&event.Current<=event.Total{w.update(event.Progress)}};if len(w.pending)>65536{w.pending=""};return n,e}
