//go:build !windows

package main

import "os/exec"

func hide(c *exec.Cmd) {}
func main()            { consoleMain() }
