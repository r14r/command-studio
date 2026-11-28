//go:build !embedded_llm

package ai

import ("context";"fmt")
func EmbeddedAvailable() bool{return false}
func openEmbedded(ctx context.Context,dir string,s Settings)(Provider,error){return nil,fmt.Errorf("embedded Go inference not compiled in; build using just install-ai")}
