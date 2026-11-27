//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd && !dragonfly
package executor
import "os/exec"
func configureCancellation(cmd *exec.Cmd){}
