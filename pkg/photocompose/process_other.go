//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !dragonfly

package photocompose

import "os/exec"

func configureProcess(cmd *exec.Cmd) {}
