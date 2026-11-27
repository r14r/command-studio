package registry
import("testing";"github.com/r14r/command-studio/internal/model";"github.com/r14r/command-studio/internal/config")
func TestExplicitOverridesPattern(t *testing.T){
 a,b:="pattern","explicit";c:=&config.Config{Patterns:map[string]config.Recipe{"build*":{Label:&a}},Recipes:map[string]config.Recipe{"build":{Label:&b}}}
 rs:=[]model.Recipe{{Name:"build",Group:"Build"}}
 got:=Apply(rs,c);if got[0].Label!="explicit"||rs[0].Label!=""{t.Fatal("invalid precedence or mutated input")}
}
