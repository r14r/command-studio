package main

import (
 "flag"
 "fmt"
)

// Define a shared flag set for desktop and terminal binaries.
// -f and --justfile point at exactly the same value.
func studioFlags(args []string)(root,file string,debug bool,err error){
 fs:=flag.NewFlagSet("command-studio",flag.ContinueOnError)
 rootPtr:=fs.String("root",".","project directory")
 filePtr:=fs.String("justfile","","explicit justfile (relative to root or absolute)")
 fs.StringVar(filePtr,"f","","alias for --justfile")
 fs.StringVar(&studioConfigOverride,"config","","explicit studio configuration (relative to root or absolute)")
 dbg:=fs.Bool("debug",false,"trace project discovery, selectors, and recipe execution to stderr")
 if err=fs.Parse(args);err!=nil{return}
 if fs.NArg()!=0{err=fmt.Errorf("unexpected argument: %s",fs.Arg(0));return}
 return *rootPtr,*filePtr,*dbg,nil
}
