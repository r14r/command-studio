package browser
import "testing"
func TestRejectNonLocalURL(t *testing.T){for _,address:=range []string{"https://example.com","http://example.com","file:///tmp/test"}{if e:=OpenWindow(address);e==nil{t.Fatal("accepted",address)}}}
func TestLinuxWindowFlags(t *testing.T){for _,c:=range candidates("linux"){if len(c)!=2||(c[1]!="--new-window"&&c[1]!="-new-window"){t.Fatal(c)}}}
