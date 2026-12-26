//go:build !windows

package search

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}
