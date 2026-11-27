package sync
import("testing";"strings";"github.com/r14r/command-studio/internal/config";"github.com/r14r/command-studio/internal/model")
func TestSelectiveSync(t *testing.T){
 c:=&config.Config{Version:1,Recipes:map[string]config.Recipe{"old":{}}}
 changes,issues:=ReconcileWith(c,[]model.Recipe{{Name:"build",Group:"Build"}},true,func(s string)bool{return !strings.HasPrefix(s,"[REMOVE]")})
 if len(changes)!=2||len(issues)!=1{t.Fatalf("%v %v",changes,issues)}
 if _,ok:=c.Recipes["old"];!ok{t.Fatal("declined removal applied")}
}
