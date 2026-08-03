//go:build !windows

package typst

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}
