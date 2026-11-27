package main
import "github.com/r14r/command-studio/internal/resolver"
var sourceNamePattern=resolver.SourceNamePattern
func resolveParameterSources(r recipe,root,justfile string,all []recipe)(recipe,error){return resolver.Resolve(r,root,justfile,all,debugLog,debugOutput)}
func runSourceRecipe(root,justfile,source string)([]string,error){return resolver.RunSource(root,justfile,source,debugLog,debugOutput)}
