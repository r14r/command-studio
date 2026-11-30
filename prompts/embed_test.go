package prompts

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
 "github.com/r14r/command-studio/schemas"
)

func TestWriteStudio(t *testing.T){
 var b bytes.Buffer
 if err:=WriteStudio(&b);err!=nil{t.Fatal(err)}
 s:=b.String()
 if !strings.Contains(s,"studio.yaml")||!strings.Contains(s,"Semantic navigation ordering"){t.Fatal("missing integration instructions")}
 _,tail,ok:=strings.Cut(s,"\n```json\n");if !ok{t.Fatal("missing schema block")}
 raw,_,ok:=strings.Cut(tail,"\n```");if !ok||!json.Valid([]byte(raw)){t.Fatal("invalid schema block")}
 if raw!=strings.TrimRight(schemas.Studio,"\n"){t.Fatal("schema differs from authoritative file")}
}
