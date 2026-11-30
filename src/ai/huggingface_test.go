package ai
import "testing"
func TestHFReferences(t *testing.T){
 if !hfRepoPattern.MatchString("Qwen/Qwen2.5-1.5B-Instruct-GGUF")||!hfFilePattern.MatchString("qwen-q4_k_m.gguf"){t.Fatal("valid reference rejected")}
 if hfRepoPattern.MatchString("../private")||hfFilePattern.MatchString("../model.gguf"){t.Fatal("unsafe reference accepted")}
}
