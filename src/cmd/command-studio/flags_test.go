package main

import "testing"

func TestStudioFlagsAliases(t *testing.T) {
 for _,tc:=range []struct{args []string;root,file string;debug bool}{
  {[]string{"--debug","-f","examples/justfile"},".","examples/justfile",true},
  {[]string{"--justfile=examples/justfile","--root","examples"},"examples","examples/justfile",false},
  {[]string{"--file","Justfile"},".","Justfile",false},
  {[]string{"-f","a","--justfile","b"},".","b",false},
 }{
  root,file,debug,err:=studioFlags(tc.args)
  if err!=nil{t.Fatalf("%v: %v",tc.args,err)}
  if root!=tc.root||file!=tc.file||debug!=tc.debug{
   t.Fatalf("%v: got root=%q file=%q debug=%v",tc.args,root,file,debug)
  }
 }
}

func TestStudioFlagsRejectUnexpectedArgs(t *testing.T){
 if _,_,_,err:=studioFlags([]string{"--debug","unexpected"});err==nil{t.Fatal("unexpected arg accepted")}
 if _,_,_,err:=studioFlags([]string{"-justfile","Justfile"});err==nil{t.Fatal("long option with one dash accepted")}
 if _,_,_,err:=studioFlags([]string{"--f","Justfile"});err==nil{t.Fatal("short option with two dashes accepted")}
 if _,_,_,err:=studioFlags([]string{"-f"});err==nil{t.Fatal("missing file accepted")}
}
