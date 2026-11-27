package main
import("testing";"bytes";"flag";"strings")
func TestServeHelp(t *testing.T){f:=newCLIFlags("serve");f.String("root",".","project root");f.alias("r","root");var b bytes.Buffer;f.SetOutput(&b);if e:=f.Parse([]string{"--help"});e!=flag.ErrHelp{t.Fatal(e)};if !strings.Contains(b.String(),"-r, --root string")||strings.Contains(b.String(),"flag: help requested"){t.Fatal(b.String())}}

func TestShortAndLongOptions(t *testing.T){
 for _,args:=range [][]string{{"-c","studio.yaml","-f","Justfile","-p","9090","-r","demo","-s","frontend/dist"},{"--config=studio.yaml","--file","Justfile","--port=9090","--root","demo","--static","frontend/dist"}}{
  f:=newCLIFlags("serve");cfg:=f.String("config","","");file:=f.String("justfile","","");port:=f.Int("port",8080,"");root:=f.String("root",".","");static:=f.String("static","","")
  for a,n:=range map[string]string{"c":"config","f":"justfile","file":"justfile","p":"port","r":"root","s":"static"}{f.alias(a,n)}
  if e:=f.Parse(args);e!=nil||*cfg!="studio.yaml"||*file!="Justfile"||*port!=9090||*root!="demo"||*static!="frontend/dist"{t.Fatal(args,e)}
 }
}
func TestHelpAliases(t *testing.T){for _,a:=range []string{"help","-h","--help"}{if e:=runWeb([]string{a});e!=nil{t.Fatal(a,e)}}}
