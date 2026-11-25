package main
import "github.com/r14r/just-wizard/internal/model"
func validIcon(name string)bool{return model.ValidIcon(name)}
func commandIcon(name string)string{return model.CommandIcon(name)}
func groupIconID(group string)string{return model.GroupIconID(group)}
