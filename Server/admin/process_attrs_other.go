//go:build !windows

package admin

import "os/exec"

func setDetachedProcessAttrs(_ *exec.Cmd) {}
