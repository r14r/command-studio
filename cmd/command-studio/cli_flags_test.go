package main
import("testing";"bytes";"flag";"strings")
func TestServeHelp(t *testing.T){f:=newCLIFlags("serve");f.String("root",".","project root");f.alias("r","root");var b bytes.Buffer;f.SetOutput(&b);if e:=f.Parse([]string{"--help"});e!=flag.ErrHelp{t.Fatal(e)};if !strings.Contains(b.String(),"-r, --root string")||strings.Contains(b.String(),"flag: help requested"){t.Fatal(b.String())}}
