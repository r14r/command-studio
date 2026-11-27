package webui
import("bytes";"testing")
func TestProgressSplit(t *testing.T){var out bytes.Buffer;var p Progress;w:=progressWriter{out:&out,update:func(v Progress){p=v}};w.Write([]byte("{\"type\":\"progress\",\"current\":"));w.Write([]byte("2,\"total\":4}\n"));if p.Current!=2||p.Total!=4{t.Fatalf("%+v",p)}}
