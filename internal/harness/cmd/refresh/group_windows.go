package main

import "os/exec"

// ownGroup does nothing: the refresh runs on a Mac.
func ownGroup(*exec.Cmd) {}
