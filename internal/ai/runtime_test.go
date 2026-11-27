package ai
import("strings";"testing")
func TestRuntimeLog(t *testing.T){l:=&runtimeLog{secret:"secret-key"};l.Write([]byte(strings.Repeat("x",40000)));l.Write([]byte("failure secret-key"));s:=l.String();if len(s)>32768||!strings.Contains(s,"failure [redacted]")||strings.Contains(s,"secret-key"){t.Fatal("invalid diagnostic buffer")}}
