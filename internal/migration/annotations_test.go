package migration
import("testing";"github.com/r14r/command-studio/internal/model";"strings")
func TestStripPreservesRecipeAndComments(t *testing.T){
 src:=[]byte("# @ui label Build\r\n# Native comment\r\nbuild:\r\n    echo ok\r\n")
 got,e:=Strip(src,[]model.Recipe{{Name:"build"}});if e!=nil||string(got)!="# Native comment\r\nbuild:\r\n    echo ok\r\n"{t.Fatalf("%q %v",got,e)}
}
func TestStripRejectsUnknown(t *testing.T){
 _,e:=Strip([]byte("# @ui unexpected data\nbuild:\n    echo ok\n"),[]model.Recipe{{Name:"build"}});if e==nil||!strings.Contains(e.Error(),"unknown"){t.Fatal(e)}
}
